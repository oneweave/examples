package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	correlationIDHeader = "X-Correlation-ID"
	eventTypeItemCreate = "examples.item.created.v1"
	maxStoredEvents     = 100
)

type probeResponse struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Probe     string `json:"probe"`
	Timestamp string `json:"timestamp"`
}

type produceEventRequest struct {
	ItemID string `json:"itemId"`
	Name   string `json:"name"`
}

type itemCreatedPayload struct {
	ItemID    string `json:"itemId"`
	Name      string `json:"name"`
	CreatedAt string `json:"createdAt"`
}

type cloudEvent struct {
	SpecVersion     string             `json:"specversion"`
	ID              string             `json:"id"`
	Source          string             `json:"source"`
	Type            string             `json:"type"`
	Time            string             `json:"time"`
	DataContentType string             `json:"datacontenttype"`
	CorrelationID   string             `json:"correlationid,omitempty"`
	Data            itemCreatedPayload `json:"data"`
}

type eventListResponse struct {
	Service string       `json:"service"`
	Events  []cloudEvent `json:"events"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type eventStore struct {
	mu     sync.RWMutex
	events []cloudEvent
}

func (s *eventStore) add(ev cloudEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.events) >= maxStoredEvents {
		s.events = s.events[1:]
	}
	s.events = append(s.events, ev)
}

func (s *eventStore) list() []cloudEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]cloudEvent, len(s.events))
	copy(out, s.events)
	return out
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("failed to encode json response", "error", err)
	}
}

func correlationID(r *http.Request, w http.ResponseWriter) string {
	cid := r.Header.Get(correlationIDHeader)
	if cid == "" {
		cid = "prod-" + time.Now().UTC().Format("20060102T150405.000000000Z")
	}
	w.Header().Set(correlationIDHeader, cid)
	return cid
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	port := envOrDefault("PORT", "8080")
	serviceName := envOrDefault("SERVICE_NAME", "event-producer-example")
	serviceVersion := envOrDefault("SERVICE_VERSION", "0.1.0")
	eventSource := "oneweave://examples/" + serviceName

	store := &eventStore{events: []cloudEvent{}}
	var seq atomic.Uint64

	mux := http.NewServeMux()

	mux.HandleFunc("GET /live", func(w http.ResponseWriter, r *http.Request) {
		correlationID(r, w)
		writeJSON(w, http.StatusOK, probeResponse{
			Status:    "ok",
			Service:   serviceName,
			Probe:     "liveness",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		correlationID(r, w)
		writeJSON(w, http.StatusOK, probeResponse{
			Status:    "ok",
			Service:   serviceName,
			Probe:     "readiness",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
	})

	mux.HandleFunc("GET /v1/events", func(w http.ResponseWriter, r *http.Request) {
		correlationID(r, w)
		writeJSON(w, http.StatusOK, eventListResponse{
			Service: serviceName,
			Events:  store.list(),
		})
	})

	mux.HandleFunc("POST /v1/events", func(w http.ResponseWriter, r *http.Request) {
		cid := correlationID(r, w)
		var req produceEventRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON body"})
			return
		}
		if req.Name == "" {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "name is required"})
			return
		}

		n := seq.Add(1)
		now := time.Now().UTC().Format(time.RFC3339)
		itemID := req.ItemID
		if itemID == "" {
			itemID = fmt.Sprintf("item-%d", n)
		}

		ev := cloudEvent{
			SpecVersion:     "1.0",
			ID:              fmt.Sprintf("evt-%d-%d", time.Now().UTC().UnixNano(), n),
			Source:          eventSource,
			Type:            eventTypeItemCreate,
			Time:            now,
			DataContentType: "application/json",
			CorrelationID:   cid,
			Data: itemCreatedPayload{
				ItemID:    itemID,
				Name:      req.Name,
				CreatedAt: now,
			},
		}

		store.add(ev)
		logger.Info("produced event",
			"eventType", ev.Type,
			"eventId", ev.ID,
			"itemId", ev.Data.ItemID,
			"correlationId", cid,
		)

		writeJSON(w, http.StatusAccepted, ev)
	})

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("starting server", "service", serviceName, "port", port, "version", serviceVersion)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down server", "service", serviceName)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
}
