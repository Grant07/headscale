# NIDConnect Telemetry Ingestion Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add an authenticated `POST /api/v1/telemetry/flows` endpoint to Headscale that validates NIDConnect telemetry envelopes and stores accepted flow rows in Headscale's configured database backend.

**Architecture:** Register a specific `/api/v1/telemetry/flows` route before the existing gRPC gateway catch-all under the authenticated `/api` router. Implement the handler in a focused `hscontrol/telemetry.go` file with small validation helpers, then persist through `hscontrol/db` using a GORM model and explicit migration.

**Tech Stack:** Go, gorilla/mux, standard `encoding/json`, standard `net/http`, existing Headscale API-key middleware, `go test`.

---

## Tasks

### Task 1: Handler Tests

**Files:**
- Create: `hscontrol/telemetry_test.go`

Steps:
- Write tests for valid database storage, invalid JSON, empty flows, wrong method, and API middleware protection.
- Run `go test ./hscontrol -run TestNIDConnectTelemetry`.
- Expected first result: compile failure because handler types do not exist.

### Task 2: Handler Implementation

**Files:**
- Create: `hscontrol/telemetry.go`

Steps:
- Define telemetry envelope structs.
- Add `NIDConnectTelemetryHandler`.
- Validate method, JSON shape, and non-empty flows.
- Store accepted flow rows through Headscale's configured database backend.
- Preserve raw client/flow JSON while extracting queryable audit fields.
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
