# NIDConnect Telemetry Ingestion Design

## Goal

Add the first Headscale-side ingestion boundary for NIDConnect flow telemetry at `POST /api/v1/telemetry/flows`.

## Scope

This slice accepts authenticated NIDConnect telemetry batches, validates their shape, and writes them to an owner-only append-only JSONL sink. It does not add analytics queries, admin UI, database migrations, or long-term retention. Those can follow once the ingestion contract is proven with the Linux client.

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

Each flow is the current `VpnTelemetryFlow` shape from NIDConnect. The server validates required batch-level fields and requires at least one flow. It preserves the full flow object in the append-only sink so early client/server schema evolution does not require immediate database migrations.

## Storage

For this first slice, accepted records are appended to JSONL:

- default path: `nidconnect-telemetry/flows.jsonl` beside the SQLite database when configured, otherwise below `nidconnect-telemetry/` in the working directory.
- override path: `HEADSCALE_NIDCONNECT_TELEMETRY_PATH`.
- directory mode: `0700`.
- file mode: `0600`.

Each line contains:

- `receivedAtUtc`
- `remoteAddr`
- `batch`

The handler never logs raw payloads, auth headers, or keys.

## Testing

Unit tests cover:

- valid batch returns `202 Accepted` and appends one JSONL record.
- empty flow batch returns `400`.
- invalid JSON returns `400`.
- wrong method returns `405`.
- storage directory/file are owner-only on Unix.

Manual integration after the client bearer-token slice:

- create a Headscale API key.
- configure `nidconnectd` with the telemetry bearer token.
- connect NIDConnect on Linux.
- generate private-network flows.
- confirm `scripts/status-linux-service.sh` reports upload success and spool count decreases.
