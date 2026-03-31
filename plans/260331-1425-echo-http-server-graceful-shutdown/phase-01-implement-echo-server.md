# Phase 01: Implement Echo HTTP Server with Graceful Shutdown

**Plan:** [plan.md](plan.md)
**Status:** 🔲 Pending
**Priority:** High
**Effort:** Small (~30 min)

## Overview

Replace the stub `cmd/app/main.go` (currently `package app`) with a working Echo HTTP server entry point with graceful shutdown.

## Key Insights

- Root `main.go` already demonstrates the exact graceful shutdown pattern to follow
- `signal.NotifyContext` + `e.Shutdown(context.Background())` is the established pattern
- Echo v4 middleware: Logger + Recover are standard in this project
- Health check endpoint (`GET /health`) is a good minimal route to include
- `cmd/app/main.go` must use `package main` — the current `package app` is wrong

## Requirements

- `package main` with `func main()`
- Echo server on `:8080`
- Middleware: `middleware.Logger()`, `middleware.Recover()`
- At least one route: `GET /health` returning `200 OK`
- Graceful shutdown on `SIGINT` / `SIGTERM`
- No new external dependencies

## Related Code Files

| Action | File |
|--------|------|
| Modify | `cmd/app/main.go` |

## Implementation Steps

1. Open `cmd/app/main.go`
2. Replace `package app` with full implementation:

```go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Routes
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// Graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Start server in background
	go func() {
		log.Println("HTTP server starting on :8080")
		if err := e.Start(":8080"); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for shutdown signal
	<-ctx.Done()
	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Shutdown error: %v", err)
	}
	log.Println("Server stopped")
}
```

> **Note:** Add `"time"` to imports for the shutdown timeout.

3. Run `go build ./cmd/app/` to verify compilation

## Todo List

- [ ] Replace `package app` stub with full `package main` implementation
- [ ] Add Echo server with Logger + Recover middleware
- [ ] Add `GET /health` route
- [ ] Implement graceful shutdown with 10s timeout
- [ ] Verify: `go build ./cmd/app/` passes

## Success Criteria

- `go build ./cmd/app/` compiles without errors
- Server starts and responds to `GET /health` → `{"status":"ok"}`
- `Ctrl+C` triggers graceful shutdown (logged + clean exit)

## Risk Assessment

| Risk | Mitigation |
|------|-----------|
| `package app` → `package main` change | Simple replace, no dependents |
| `go.mod` missing Echo dep | Already present — used by root `main.go` |

## Security Considerations

- No auth needed for a health endpoint
- `Recover()` middleware prevents panics from crashing server

## Next Steps

- After implementation, run `go build ./cmd/app/` to validate
- Optionally run `go vet ./cmd/app/` for static analysis
