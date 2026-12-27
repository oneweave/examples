package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const correlationIDHeader = "X-Correlation-ID"

type probeResponse struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Probe     string `json:"probe"`
	Timestamp string `json:"timestamp"`
}

type helloResponse struct {
	Message       string `json:"message"`
	Runtime       string `json:"runtime"`
	Service       string `json:"service"`
	Version       string `json:"version"`
	Environment   string `json:"environment"`
	CorrelationID string `json:"correlationId"`
	Timestamp     string `json:"timestamp"`
}

type echoResponse struct {
	Service       string `json:"service"`
	Runtime       string `json:"runtime"`
	CorrelationID string `json:"correlationId"`
	Payload       any    `json:"payload"`
	Timestamp     string `json:"timestamp"`
}

type errorResponse struct {
	Error string `json:"error"`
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
		cid = "go-" + time.Now().UTC().Format("20060102T150405.000000000Z")
	}
	w.Header().Set(correlationIDHeader, cid)
	return cid
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	port := envOrDefault("PORT", "8080")
	serviceName := envOrDefault("SERVICE_NAME", "custom-manifest-example")
	serviceVersion := envOrDefault("SERVICE_VERSION", "1.0.0")
	environment := envOrDefault("ENVIRONMENT", "development")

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

	mux.HandleFunc("GET /v1/hello", func(w http.ResponseWriter, r *http.Request) {
		cid := correlationID(r, w)
		writeJSON(w, http.StatusOK, helloResponse{
			Message:       "hello from " + serviceName,
			Runtime:       "go",
			Service:       serviceName,
			Version:       serviceVersion,
			Environment:   environment,
			CorrelationID: cid,
			Timestamp:     time.Now().UTC().Format(time.RFC3339),
		})
	})

	mux.HandleFunc("POST /v1/echo", func(w http.ResponseWriter, r *http.Request) {
		cid := correlationID(r, w)
		var payload any
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON body"})
			return
		}
		writeJSON(w, http.StatusOK, echoResponse{
			Service:       serviceName,
			Runtime:       "go",
			CorrelationID: cid,
			Payload:       payload,
			Timestamp:     time.Now().UTC().Format(time.RFC3339),
		})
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
