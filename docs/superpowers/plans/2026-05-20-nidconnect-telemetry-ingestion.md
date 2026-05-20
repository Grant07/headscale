# NIDConnect Telemetry Ingestion Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add an authenticated `POST /api/v1/telemetry/flows` endpoint to Headscale that validates NIDConnect telemetry envelopes and appends accepted batches to an owner-only JSONL sink.

**Architecture:** Register a specific `/api/v1/telemetry/flows` route before the existing gRPC gateway catch-all under the authenticated `/api` router. Implement the handler in a focused `hscontrol/telemetry.go` file with small validation and append helpers. Keep storage file-based for this first slice to avoid premature database schema work.

**Tech Stack:** Go, gorilla/mux, standard `encoding/json`, standard `net/http`, existing Headscale API-key middleware, `go test`.

---

## Tasks

### Task 1: Handler Tests

**Files:**
- Create: `hscontrol/telemetry_test.go`

Steps:
- Write tests for valid append, invalid JSON, empty flows, wrong method, and Unix file modes.
- Run `go test ./hscontrol -run TestNIDConnectTelemetry`.
- Expected first result: compile failure because handler types do not exist.

### Task 2: Handler Implementation

**Files:**
- Create: `hscontrol/telemetry.go`

Steps:
- Define telemetry envelope structs.
- Add `NIDConnectTelemetryHandler`.
- Validate method, JSON shape, and non-empty flows.
- Append accepted batches to JSONL.
- Use `HEADSCALE_NIDCONNECT_TELEMETRY_PATH` when set.
- Derive default path from SQLite DB path when available.
- Set directory mode `0700` and file mode `0600`.
- Run `gofmt`.
- Run `go test ./hscontrol -run TestNIDConnectTelemetry`.

### Task 3: Router Registration

**Files:**
- Modify: `hscontrol/app.go`

Steps:
- Register `apiRouter.HandleFunc("/v1/telemetry/flows", h.NIDConnectTelemetryHandler).Methods(http.MethodPost)` before `apiRouter.PathPrefix("/v1/")`.
- Run `go test ./hscontrol -run TestNIDConnectTelemetry`.
- Run `go test ./hscontrol/...` if package-local tests are practical.

### Task 4: Commit

Steps:
- Run `git diff --check`.
- Run focused tests.
- Commit spec, plan, tests, and implementation with message `Add NIDConnect telemetry ingestion`.
