# Protobuf Generation Instructions

## Issue
The protobuf code generation requires running `make generate`, which uses the `buf` tool to generate Go code from .proto files. This process needs to download dependencies from buf.build.

## Network Restriction Encountered
When attempting to generate protobuf code in the current environment, we encountered:
```
Failure: decode proto/buf.lock: permission_denied: 403 Forbidden
```

This indicates network access to buf.build is restricted.

## How to Generate Protobuf Code

You'll need to run the protobuf generation in an environment with network access to buf.build. Here are your options:

### Option 1: Local Development Machine
On your development machine with network access:

```bash
# Make sure you have buf installed
go install github.com/bufbuild/buf/cmd/buf@latest

# Generate the protobuf code
make generate

# Commit the generated files
git add gen/
git commit -m "chore: Regenerate protobuf code with traffic stats"
git push
```

### Option 2: Using Nix (Recommended for this project)
The headscale project uses Nix for reproducible builds:

```bash
# Enter the nix development shell (has all tools including buf)
nix develop

# Generate protobuf code
make generate

# Commit and push
git add gen/
git commit -m "chore: Regenerate protobuf code with traffic stats"
git push
```

### Option 3: Docker/CI Environment
If you have CI set up, you can trigger a build there which will regenerate the protobuf files.

## What Needs to Be Generated

The following protobuf changes need to be compiled:

1. **proto/headscale/v1/node.proto** - Added:
   - `NodeTrafficStats` message
   - `NodeTrafficLog` message
   - `TrafficLogEntry` message
   - `ReportNodeTrafficRequest` message
   - `ReportNodeTrafficResponse` message
   - `GetNodeTrafficStatsRequest` message
   - `GetNodeTrafficStatsResponse` message
   - `GetNodeTrafficLogsRequest` message
   - `GetNodeTrafficLogsResponse` message
   - `Node.traffic_stats` optional field

2. **proto/headscale/v1/headscale.proto** - Added:
   - `ReportNodeTraffic` RPC endpoint
   - `GetNodeTrafficStats` RPC endpoint
   - `GetNodeTrafficLogs` RPC endpoint

## Files That Will Be Generated/Updated

After running `make generate`, the following files will be created/updated:
- `gen/go/headscale/v1/node.pb.go` - Go structs for node messages
- `gen/go/headscale/v1/headscale.pb.go` - Go client/server interfaces
- `gen/go/headscale/v1/headscale_grpc.pb.go` - gRPC service implementations
- `gen/go/headscale/v1/headscale.pb.gw.go` - gRPC-Gateway HTTP handlers
- `gen/openapiv2/headscale/v1/*.swagger.json` - OpenAPI/Swagger specs

## Verifying Generation Was Successful

After generation, verify the code compiles:

```bash
go build ./...
```

If there are any compilation errors, they'll likely be in the gRPC handler functions that reference the new protobuf types. The handlers in `hscontrol/grpcv1_traffic.go` should work correctly with the generated code.

## Current State

All Go implementation code is complete and committed:
- ✅ Database models (`hscontrol/types/node_traffic.go`)
- ✅ Database layer (`hscontrol/db/node_traffic.go`)
- ✅ gRPC handlers (`hscontrol/grpcv1_traffic.go`)
- ✅ Database migration (`hscontrol/db/db.go`)
- ✅ Proto definitions (`proto/headscale/v1/*.proto`)
- ⏳ Generated protobuf code (needs `make generate`)

## Next Steps

1. Run `make generate` in an environment with network access
2. Commit the generated files
3. Build and test: `make build && make test`
4. Deploy and test with your modified Tailscale client

## Alternative: Manual Protoc Generation

If buf continues to have issues, you can use protoc directly, but you'll need to manually install all the required protoc plugins:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest

# Then manually run protoc commands (see buf.gen.yaml for exact flags)
```

However, using `buf` via `make generate` is the recommended approach for this project.
