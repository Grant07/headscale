# NIDConnect Telemetry Ingestion Design

## Goal

Add the first Headscale-side ingestion boundary for NIDConnect flow telemetry at `POST /api/v1/telemetry/flows`.

## Scope

This slice accepts authenticated NIDConnect telemetry batches, validates their shape, and writes them through Headscale's configured database backend. It does not add analytics queries, admin UI, or long-term retention. Those can follow once the ingestion contract is proven with the Linux client.

## Authentication

The endpoint lives under the existing `/api` router and uses Headscale's existing Bearer API-key middleware. That matches the current `401 Unauthorized` seen from NIDConnect: the client reaches the right path but has no API key yet.

The follow-up client slice should send a deployment-provided telemetry bearer token. Pre-auth keys must not be reused for telemetry upload.

## Endpoint

```text
POST /api/v1/telemetry/flows
Authorization: Bearer <headscale-api-key>
Content-Type: application/json
```

Successful requests return:

```json
{"accepted":true,"flows":1}
```

Malformed payloads return `400`. Wrong methods return `405`. Missing or invalid bearer token is handled by existing middleware as `401`.

## Payload

The endpoint accepts the NIDConnect client envelope:

- `capturedAtUtc`
- `uploadedAtUtc`
- `client`
- `flows`

Each flow is the current `VpnTelemetryFlow` shape from NIDConnect. The server validates required batch-level fields and requires at least one flow. It stores queryable audit columns and preserves the full flow object so early client/server schema evolution does not require immediate database migrations.

## Storage

Accepted records are stored in the same database backend selected by the Headscale configuration:

- SQLite deployments store telemetry in the Headscale SQLite database.
- Postgres deployments store telemetry in the configured Postgres database.
- The table is `nidconnect_telemetry_flows`.
- Each flow becomes one row with queryable actor, source, destination, protocol, timing, duration, and byte-count columns.
- Raw `client` and `flow` JSON are retained in text columns for forward-compatible schema evolution.

The handler never logs raw payloads, auth headers, or keys.

## Testing

Unit tests cover:

- valid batch returns `202 Accepted` and stores one database row per flow.
- empty flow batch returns `400`.
- invalid JSON returns `400`.
- wrong method returns `405`.
- SQLite schema validation includes the telemetry table and indexes.

Manual integration after the client bearer-token slice:

- create a Headscale API key.
- configure `nidconnectd` with the telemetry bearer token.
- connect NIDConnect on Linux.
- generate private-network flows.
- confirm `scripts/status-linux-service.sh` reports upload success and spool count decreases.
