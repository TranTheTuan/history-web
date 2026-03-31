package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo-contrib/echoprometheus"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// Structured JSON logging via stdlib slog
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	e := echo.New()
	e.HideBanner = true

	// Middleware: recovery first, then metrics, then request logging
	// Recover before Prometheus ensures panics are caught before metric recording ends
	e.Use(middleware.Recover())
	e.Use(echoprometheus.NewMiddleware("app")) // records request duration & counts per route
	e.Use(middleware.RequestLogger())

	// Routes
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// Expose Prometheus scrape endpoint
	e.GET("/metrics", echoprometheus.NewHandler())

	// Graceful shutdown: capture SIGINT / SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// serverErr receives fatal startup errors from the server goroutine
	serverErr := make(chan error, 1)

	go func() {
		logger.Info("HTTP server starting", "addr", ":8080")
		if err := e.Start(":8080"); err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
	}()

	// Block until either a shutdown signal or a fatal server error
	select {
	case <-ctx.Done():
		logger.Info("Shutting down server...")
	case err := <-serverErr:
		logger.Error("Server error", "err", err)
		stop() // cancel context so deferred cleanup runs
	}

	// Allow up to 10 seconds for in-flight requests to complete
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(shutdownCtx); err != nil {
		logger.Error("Shutdown error", "err", err)
	}
	logger.Info("Server stopped")
}
