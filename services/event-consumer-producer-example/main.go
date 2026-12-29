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
	correlationIDHeader    = "X-Correlation-ID"
	eventTypeItemCreated   = "examples.item.created.v1"
	eventTypeItemProcessed = "examples.item.processed.v1"
	maxStoredEvents        = 100
)

type probeResponse struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Probe     string `json:"probe"`
	Timestamp string `json:"timestamp"`
}

type itemCreatedPayload struct {
	ItemID    string `json:"itemId"`
	Name      string `json:"name"`
	CreatedAt string `json:"createdAt"`
}

type itemProcessedPayload struct {
	ItemID        string `json:"itemId"`
	Name          string `json:"name"`
	SourceEventID string `json:"sourceEventId"`
	ProcessedBy   string `json:"processedBy"`
	ProcessedAt   string `json:"processedAt"`
}

type incomingEvent struct {
	SpecVersion     string             `json:"specversion,omitempty"`
	ID              string             `json:"id"`
	Source          string             `json:"source,omitempty"`
	Type            string             `json:"type"`
	Time            string             `json:"time,omitempty"`
	DataContentType string             `json:"datacontenttype,omitempty"`
	CorrelationID   string             `json:"correlationid,omitempty"`
	Data            itemCreatedPayload `json:"data"`
}

type outgoingEvent struct {
	SpecVersion     string               `json:"specversion"`
	ID              string               `json:"id"`
	Source          string               `json:"source"`
	Type            string               `json:"type"`
	Time            string               `json:"time"`
	DataContentType string               `json:"datacontenttype"`
	CorrelationID   string               `json:"correlationid,omitempty"`
	Data            itemProcessedPayload `json:"data"`
}

type eventHistoryResponse struct {
	Service  string          `json:"service"`
	Consumed []incomingEvent `json:"consumed"`
	Produced []outgoingEvent `json:"produced"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type eventHistory struct {
	mu       sync.RWMutex
	consumed []incomingEvent
	produced []outgoingEvent
}

func (h *eventHistory) record(in incomingEvent, out outgoingEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.consumed) >= maxStoredEvents {
		h.consumed = h.consumed[1:]
	}
	if len(h.produced) >= maxStoredEvents {
		h.produced = h.produced[1:]
	}
	h.consumed = append(h.consumed, in)
	h.produced = append(h.produced, out)
}

func (h *eventHistory) snapshot() ([]incomingEvent, []outgoingEvent) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	consumed := make([]incomingEvent, len(h.consumed))
	copy(consumed, h.consumed)
	produced := make([]outgoingEvent, len(h.produced))
	copy(produced, h.produced)
	return consumed, produced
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
		cid = "cp-" + time.Now().UTC().Format("20060102T150405.000000000Z")
	}
	w.Header().Set(correlationIDHeader, cid)
	return cid
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	port := envOrDefault("PORT", "8080")
	serviceName := envOrDefault("SERVICE_NAME", "event-consumer-producer-example")
	serviceVersion := envOrDefault("SERVICE_VERSION", "0.1.0")
	eventSource := "oneweave://examples/" + serviceName

	history := &eventHistory{
		consumed: []incomingEvent{},
		produced: []outgoingEvent{},
	}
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
		consumed, produced := history.snapshot()
		writeJSON(w, http.StatusOK, eventHistoryResponse{
			Service:  serviceName,
			Consumed: consumed,
			Produced: produced,
		})
	})

	mux.HandleFunc("POST /events/item-created", func(w http.ResponseWriter, r *http.Request) {
		cid := correlationID(r, w)
		var in incomingEvent
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON body"})
			return
		}
		if in.Type != eventTypeItemCreated {
			writeJSON(w, http.StatusBadRequest, errorResponse{
				Error: fmt.Sprintf("unexpected event type %q: expected %q", in.Type, eventTypeItemCreated),
			})
			return
		}
		if in.ID == "" {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "event id is required"})
			return
		}
		if in.Data.ItemID == "" {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "data.itemId is required"})
			return
		}

		if in.CorrelationID != "" {
			cid = in.CorrelationID
			w.Header().Set(correlationIDHeader, cid)
		}

		n := seq.Add(1)
		now := time.Now().UTC().Format(time.RFC3339)

		out := outgoingEvent{
			SpecVersion:     "1.0",
			ID:              fmt.Sprintf("evt-%d-%d", time.Now().UTC().UnixNano(), n),
			Source:          eventSource,
			Type:            eventTypeItemProcessed,
			Time:            now,
			DataContentType: "application/json",
			CorrelationID:   cid,
			Data: itemProcessedPayload{
				ItemID:        in.Data.ItemID,
				Name:          in.Data.Name,
				SourceEventID: in.ID,
				ProcessedBy:   serviceName,
				ProcessedAt:   now,
			},
		}

		history.record(in, out)
		logger.Info("consumed and produced event",
			"consumedEventType", in.Type,
			"consumedEventId", in.ID,
			"producedEventType", out.Type,
			"producedEventId", out.ID,
			"itemId", out.Data.ItemID,
			"correlationId", cid,
		)

		writeJSON(w, http.StatusAccepted, out)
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
