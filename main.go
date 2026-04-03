package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	defaultPort            = "8000"
	defaultResponseMessage = "Service request succeeded!"
	defaultAllowOrigin     = "*"

	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 10 * time.Second
	idleTimeout       = 60 * time.Second
	shutdownTimeout   = 5 * time.Second
	maxHeaderBytes    = 1 << 20 // 1 MiB
)

// Config stores runtime application settings.
type Config struct {
	Port            string
	ResponseMessage string
	AllowOrigin     string
}

// statusResponseWriter captures HTTP status code for logging.
type statusResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *statusResponseWriter) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func main() {
	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	var isShuttingDown atomic.Bool

	mux := http.NewServeMux()

	mux.HandleFunc("/", methodHandler(http.MethodGet, cfg.AllowOrigin, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		if isShuttingDown.Load() {
			http.Error(w, "service is shutting down", http.StatusServiceUnavailable)
			return
		}

		setCommonHeaders(w, cfg.AllowOrigin)
		w.WriteHeader(http.StatusOK)

		if _, err := w.Write([]byte(cfg.ResponseMessage)); err != nil {
			log.Printf("write response error: %v", err)
		}
	}))

	mux.HandleFunc("/health", methodHandler(http.MethodGet, cfg.AllowOrigin, func(w http.ResponseWriter, r *http.Request) {
		setCommonHeaders(w, cfg.AllowOrigin)
		w.WriteHeader(http.StatusOK)

		if _, err := w.Write([]byte("ok")); err != nil {
			log.Printf("write response error: %v", err)
		}
	}))

	mux.HandleFunc("/ready", methodHandler(http.MethodGet, cfg.AllowOrigin, func(w http.ResponseWriter, r *http.Request) {
		setCommonHeaders(w, cfg.AllowOrigin)

		if isShuttingDown.Load() {
			http.Error(w, "not ready", http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(http.StatusOK)

		if _, err := w.Write([]byte("ready")); err != nil {
			log.Printf("write response error: %v", err)
		}
	}))

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           loggingMiddleware(recoveryMiddleware(mux)),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
	}

	go func() {
		log.Printf("server starting on port %s", cfg.Port)

		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	stop()

	isShuttingDown.Store(true)
	log.Println("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)

		if closeErr := server.Close(); closeErr != nil {
			log.Printf("force close failed: %v", closeErr)
		}
	}

	log.Println("server stopped cleanly")
}

// loadConfig reads environment variables and validates them.
func loadConfig() (Config, error) {
	cfg := Config{
		Port:            getEnv("PORT", defaultPort),
		ResponseMessage: getEnv("RESPONSE_MESSAGE", defaultResponseMessage),
		AllowOrigin:     getEnv("ALLOW_ORIGIN", defaultAllowOrigin),
	}

	if err := validatePort(cfg.Port); err != nil {
		return Config{}, err
	}

	if strings.TrimSpace(cfg.ResponseMessage) == "" {
		return Config{}, errors.New("RESPONSE_MESSAGE must not be empty")
	}

	if strings.TrimSpace(cfg.AllowOrigin) == "" {
		return Config{}, errors.New("ALLOW_ORIGIN must not be empty")
	}

	return cfg, nil
}

// getEnv returns environment variable or fallback value.
func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

// validatePort checks if PORT is a valid TCP port.
func validatePort(port string) error {
	parsedPort, err := strconv.Atoi(port)
	if err != nil {
		return fmt.Errorf("PORT must be a valid integer: %w", err)
	}

	if parsedPort < 1 || parsedPort > 65535 {
		return errors.New("PORT must be between 1 and 65535")
	}

	return nil
}

// setCommonHeaders adds CORS and basic security headers.
func setCommonHeaders(w http.ResponseWriter, allowOrigin string) {
	w.Header().Set("Access-Control-Allow-Origin", allowOrigin)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
}

// methodHandler allows only a specific HTTP method.
func methodHandler(allowedMethod, allowOrigin string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			setCommonHeaders(w, allowOrigin)
			w.Header().Set("Access-Control-Allow-Methods", allowedMethod+", OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if r.Method != allowedMethod {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		next(w, r)
	}
}

// loggingMiddleware logs request details.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startedAt := time.Now()

		wrappedWriter := &statusResponseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(wrappedWriter, r)

		duration := time.Since(startedAt)
		log.Printf("method=%s path=%s status=%d duration=%s", r.Method, r.URL.Path, wrappedWriter.statusCode, duration)
	})
}

// recoveryMiddleware recovers from panics.
func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("panic recovered: %v", recovered)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
