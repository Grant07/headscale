# Node Traffic Statistics Implementation

## Overview

This implementation adds comprehensive traffic statistics tracking to headscale, allowing modified Tailscale clients (particularly subnet routers) to report traffic data to the coordination server.

## Features Implemented

### 1. Database Schema
Two new tables have been added:

- **`node_traffic_stats`**: Stores aggregate TX/RX bytes per node
  - `node_id`: Foreign key to nodes table
  - `total_tx_bytes`: Total bytes transmitted
  - `total_rx_bytes`: Total bytes received
  - `last_updated`: Last update timestamp

- **`node_traffic_logs`**: Stores directional traffic records
  - `node_id`: Foreign key to nodes table
  - `source_ip`: Source IP address (node's IP)
  - `destination_ip`: Destination IP address
  - `bytes_sent`: Bytes sent in this reporting period
  - `bytes_received`: Bytes received in this reporting period
  - `timestamp`: When this traffic occurred
  - Indexed on: `node_id`, `timestamp`, `destination_ip`

### 2. Data Models
New Go types in `hscontrol/types/node_traffic.go`:
- `NodeTrafficStats`: Aggregate statistics
- `NodeTrafficLog`: Individual directional traffic entries
- Proto conversion methods for both types

### 3. Database Layer
New file `hscontrol/db/node_traffic.go` with functions:
- `GetNodeTrafficStats()`: Retrieve stats for a node
- `UpsertNodeTrafficStats()`: Update/insert aggregate stats
- `InsertNodeTrafficLogs()`: Batch insert traffic logs
- `GetNodeTrafficLogs()`: Query logs with filters (time range, destination IP, limit)
- `DeleteOldTrafficLogs()`: Cleanup old logs (for retention policies)

### 4. gRPC API Endpoints
Three new endpoints added to the headscale service:

#### `POST /api/v1/node/{node_id}/traffic`
**ReportNodeTraffic**: Accepts traffic data from clients
- Request includes: aggregate TX/RX bytes and array of traffic log entries
- Logs are aggregated per reporting cycle per destination IP
- Returns success/failure status

#### `GET /api/v1/node/{node_id}/traffic/stats`
**GetNodeTrafficStats**: Retrieve aggregate statistics
- Returns total TX/RX bytes and last update time

#### `GET /api/v1/node/{node_id}/traffic/logs`
**GetNodeTrafficLogs**: Query directional traffic logs
- Optional filters:
  - `start_time`: Filter logs after this timestamp
  - `end_time`: Filter logs before this timestamp
  - `destination_ip`: Filter by specific destination
  - `limit`: Max results (default: 100, max: 1000)
- Returns logs sorted by timestamp (most recent first)

### 5. Integration with Existing Endpoints

#### `GET /api/v1/node/{node_id}` (GetNode)
Modified to automatically include traffic statistics in the response via the `traffic_stats` field in the Node protobuf message.

## Client Integration

Modified Tailscale clients should:

1. **Collect Traffic Data**: Track bytes sent/received per destination IP
2. **Aggregate Data**: Group by destination IP over the reporting period (typically 2-minute intervals, matching Tailscale's normal broadcast cycle)
3. **Report to Server**: Call `ReportNodeTraffic` endpoint with:
   ```protobuf
   {
     "node_id": <node_id>,
     "total_tx_bytes": <cumulative_total>,
     "total_rx_bytes": <cumulative_total>,
     "traffic_logs": [
       {
         "source_ip": "<node_ip>",
         "destination_ip": "<dest_ip>",
         "bytes_sent": <bytes>,
         "bytes_received": <bytes>,
         "timestamp": <when>
       },
       ...
     ]
   }
   ```

## Storage Considerations

### Cost Estimate
- Per log entry: ~100 bytes (timestamp, IPs, byte counters)
- Busy subnet router (100 unique destinations per 2-min cycle):
  - 100 entries/cycle × 720 cycles/day = 72,000 entries/day
  - ~7 MB/day
  - ~2.5 GB/year per busy node

This is very manageable for most deployments!

### Data Retention
The implementation includes a `DeleteOldTrafficLogs()` function for cleanup. Consider setting up a cron job or periodic task to call this function. Example retention policies:
- 7 days for high-traffic environments
- 30 days for moderate traffic
- 90+ days for low-traffic/audit requirements

## Database Migration

Migration ID: `202511131200`

The migration automatically creates both tables with proper indexes and foreign key constraints. It will run automatically on next headscale startup.

## Next Steps Required

### 1. Generate Protobuf Code
Run this command in your development environment (requires buf tool):
```bash
make generate
```

This will generate the Go code from the updated protobuf definitions in:
- `proto/headscale/v1/node.proto`
- `proto/headscale/v1/headscale.proto`

### 2. Build and Test
```bash
# Build headscale
make build

# Run tests
make test
```

### 3. Modify Tailscale Client
You'll need to modify your Tailscale Linux client to:
1. Track traffic statistics
2. Call the new gRPC endpoint during regular update cycles
3. Handle responses appropriately

### 4. Optional: Add Data Retention Job
Consider adding a cleanup task, e.g., in your headscale startup or as a separate cron:

```go
// Delete logs older than 30 days
deleted, err := db.DeleteOldTrafficLogs(30 * 24 * time.Hour)
```

## API Usage Examples

### Query traffic logs for a node
```bash
curl -H "Authorization: Bearer $API_KEY" \
  "https://headscale.example.com/api/v1/node/123/traffic/logs?limit=50"
```

### Query traffic to a specific destination
```bash
curl -H "Authorization: Bearer $API_KEY" \
  "https://headscale.example.com/api/v1/node/123/traffic/logs?destination_ip=172.19.114.189&limit=100"
```

### Get aggregate stats
```bash
curl -H "Authorization: Bearer $API_KEY" \
  "https://headscale.example.com/api/v1/node/123/traffic/stats"
```

### Report traffic from client
```bash
curl -X POST -H "Authorization: Bearer $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "node_id": 123,
    "total_tx_bytes": 1048576,
    "total_rx_bytes": 2097152,
    "traffic_logs": [
      {
        "source_ip": "100.64.0.5",
        "destination_ip": "172.19.114.189",
        "bytes_sent": 65536,
        "bytes_received": 131072,
        "timestamp": "2025-11-13T12:00:00Z"
      }
    ]
  }' \
  "https://headscale.example.com/api/v1/node/123/traffic"
```

## Files Modified/Created

### Created:
- `hscontrol/types/node_traffic.go` - Data models
- `hscontrol/db/node_traffic.go` - Database layer
- `hscontrol/grpcv1_traffic.go` - gRPC handlers
- `TRAFFIC_STATS_IMPLEMENTATION.md` - This document

### Modified:
- `hscontrol/db/db.go` - Added migration
- `hscontrol/grpcv1.go` - Modified GetNode to include traffic stats
- `proto/headscale/v1/node.proto` - Added traffic messages and traffic_stats field to Node
- `proto/headscale/v1/headscale.proto` - Added traffic RPC endpoints

## Architecture Notes

1. **Efficient Storage**: Logs are aggregated at the client side per reporting interval, avoiding one entry per packet/connection
2. **Indexed Queries**: Database indexes on `node_id`, `timestamp`, and `destination_ip` ensure fast queries
3. **Optional Data**: Traffic stats are optional in Node responses, avoiding expensive queries for ListNodes
4. **Backward Compatible**: Existing endpoints work unchanged; new fields are optional
5. **Scalable**: Batch inserts and proper indexing handle high-volume traffic data

## Security Considerations

1. **Authentication**: All endpoints require proper API key authentication (enforced by existing headscale middleware)
2. **Authorization**: Nodes can only report their own traffic (validated by node_id check)
3. **Input Validation**: Consider adding rate limiting on ReportNodeTraffic to prevent abuse
4. **Data Privacy**: Traffic logs contain IP addresses; ensure compliance with privacy policies

## Troubleshooting

### Migration Issues
If migration fails, check:
- Database has sufficient permissions to create tables
- No naming conflicts with existing tables
- Foreign key constraints are supported (PostgreSQL/SQLite with foreign_keys enabled)

### Performance Issues
If queries are slow:
- Check indexes are created: `\d node_traffic_logs` in PostgreSQL
- Consider partitioning logs table by timestamp for very high volumes
- Adjust default query limits
- Implement data retention to keep table size manageable

## Future Enhancements

Potential improvements for future iterations:
1. **Aggregation Views**: Pre-computed hourly/daily statistics
2. **Export API**: Bulk export for external analytics
3. **Alerting**: Webhook notifications for unusual traffic patterns
4. **Dashboard**: Web UI for traffic visualization
5. **Protocol Information**: Track protocol/port information in logs
6. **Bandwidth Limits**: Enforce per-node quotas based on statistics
