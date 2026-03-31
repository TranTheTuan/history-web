# Plan: Simple Echo HTTP Server with Graceful Shutdown

**Created:** 2026-03-31
**Mode:** Fast
**Target file:** `cmd/app/main.go`

## Overview

Implement a minimal HTTP server using the Echo framework with graceful shutdown in `cmd/app/main.go`. Echo is already a project dependency (used in root `main.go`). The existing `cmd/app/main.go` currently only contains `package app` — it needs to be replaced with a proper `package main` entry point.

## Phases

| # | Phase | Status | File |
|---|-------|--------|------|
| 1 | [Implement HTTP server](phase-01-implement-echo-server.md) | ✅ Complete | `cmd/app/main.go` |

## Key Decisions

- **Package:** Must be `package main` (not `package app` as currently written)
- **Echo version:** `github.com/labstack/echo/v4` — already in `go.mod` / used by root `main.go`
- **Graceful shutdown:** Use `os/signal` + `signal.NotifyContext` + `e.Shutdown()` — same pattern as root `main.go`
- **Port:** `:8080` (matches existing convention)
- **Middleware:** Recover → echoprometheus → RequestLogger
- **Monitoring:** `echoprometheus` middleware + `GET /metrics` scrape endpoint
- **Logging:** `log/slog` with JSON handler (stdlib, no extra dep)
- **Startup error handling:** channel-based (no `os.Exit` in goroutine)

## Dependencies

- `github.com/labstack/echo/v4` (added)
- `github.com/labstack/echo-contrib/echoprometheus` (added)
- Standard library: `context`, `os/signal`, `syscall`, `log/slog`, `net/http`, `time`
