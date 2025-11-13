package hscontrol

import (
	"context"
	"time"

	v1 "github.com/juanfont/headscale/gen/go/headscale/v1"
	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/rs/zerolog/log"
)

// ReportNodeTraffic handles traffic statistics reported by clients.
func (api headscaleV1APIServer) ReportNodeTraffic(
	ctx context.Context,
	request *v1.ReportNodeTrafficRequest,
) (*v1.ReportNodeTrafficResponse, error) {
	nodeID := types.NodeID(request.GetNodeId())

	// Verify node exists
	_, err := api.h.db.GetNodeByID(nodeID)
	if err != nil {
		log.Error().
			Err(err).
			Uint64("node_id", uint64(nodeID)).
			Msg("Node not found when reporting traffic")
		return &v1.ReportNodeTrafficResponse{
			Success: false,
			Message: "Node not found",
		}, err
	}

	// Update aggregate statistics
	err = api.h.db.UpsertNodeTrafficStats(
		nodeID,
		request.GetTotalTxBytes(),
		request.GetTotalRxBytes(),
	)
	if err != nil {
		log.Error().
			Err(err).
			Uint64("node_id", uint64(nodeID)).
			Msg("Failed to upsert node traffic stats")
		return &v1.ReportNodeTrafficResponse{
			Success: false,
			Message: "Failed to save traffic statistics",
		}, err
	}

	// Insert traffic logs if provided
	if len(request.GetTrafficLogs()) > 0 {
		logs := make([]types.NodeTrafficLog, 0, len(request.GetTrafficLogs()))
		now := time.Now()

		for _, logEntry := range request.GetTrafficLogs() {
			var timestamp time.Time
			if logEntry.GetTimestamp() != nil {
				timestamp = logEntry.GetTimestamp().AsTime()
			} else {
				timestamp = now
			}

			logs = append(logs, types.NodeTrafficLog{
				NodeID:        nodeID,
				SourceIP:      logEntry.GetSourceIp(),
				DestinationIP: logEntry.GetDestinationIp(),
				BytesSent:     logEntry.GetBytesSent(),
				BytesReceived: logEntry.GetBytesReceived(),
				Timestamp:     timestamp,
			})
		}

		err = api.h.db.InsertNodeTrafficLogs(logs)
		if err != nil {
			log.Error().
				Err(err).
				Uint64("node_id", uint64(nodeID)).
				Int("log_count", len(logs)).
				Msg("Failed to insert node traffic logs")
			return &v1.ReportNodeTrafficResponse{
				Success: false,
				Message: "Failed to save traffic logs",
			}, err
		}

		log.Debug().
			Uint64("node_id", uint64(nodeID)).
			Int("log_count", len(logs)).
			Uint64("tx_bytes", request.GetTotalTxBytes()).
			Uint64("rx_bytes", request.GetTotalRxBytes()).
			Msg("Successfully reported node traffic")
	}

	return &v1.ReportNodeTrafficResponse{
		Success: true,
		Message: "Traffic statistics recorded successfully",
	}, nil
}

// GetNodeTrafficStats retrieves traffic statistics for a specific node.
func (api headscaleV1APIServer) GetNodeTrafficStats(
	ctx context.Context,
	request *v1.GetNodeTrafficStatsRequest,
) (*v1.GetNodeTrafficStatsResponse, error) {
	nodeID := types.NodeID(request.GetNodeId())

	// Verify node exists
	_, err := api.h.db.GetNodeByID(nodeID)
	if err != nil {
		log.Error().
			Err(err).
			Uint64("node_id", uint64(nodeID)).
			Msg("Node not found when getting traffic stats")
		return nil, err
	}

	stats, err := api.h.db.GetNodeTrafficStats(nodeID)
	if err != nil {
		log.Error().
			Err(err).
			Uint64("node_id", uint64(nodeID)).
			Msg("Failed to get node traffic stats")
		return nil, err
	}

	return &v1.GetNodeTrafficStatsResponse{
		Stats: stats.Proto(),
	}, nil
}

// GetNodeTrafficLogs retrieves traffic logs for a specific node with optional filters.
func (api headscaleV1APIServer) GetNodeTrafficLogs(
	ctx context.Context,
	request *v1.GetNodeTrafficLogsRequest,
) (*v1.GetNodeTrafficLogsResponse, error) {
	nodeID := types.NodeID(request.GetNodeId())

	// Verify node exists
	_, err := api.h.db.GetNodeByID(nodeID)
	if err != nil {
		log.Error().
			Err(err).
			Uint64("node_id", uint64(nodeID)).
			Msg("Node not found when getting traffic logs")
		return nil, err
	}

	var startTime *time.Time
	if request.StartTime != nil {
		t := request.StartTime.AsTime()
		startTime = &t
	}

	var endTime *time.Time
	if request.EndTime != nil {
		t := request.EndTime.AsTime()
		endTime = &t
	}

	var destinationIP *string
	if request.DestinationIp != nil {
		destinationIP = request.DestinationIp
	}

	limit := int(request.GetLimit())
	if limit == 0 {
		limit = 100 // Default limit
	}

	logs, err := api.h.db.GetNodeTrafficLogs(
		nodeID,
		startTime,
		endTime,
		destinationIP,
		limit,
	)
	if err != nil {
		log.Error().
			Err(err).
			Uint64("node_id", uint64(nodeID)).
			Msg("Failed to get node traffic logs")
		return nil, err
	}

	// Convert to proto
	protoLogs := make([]*v1.NodeTrafficLog, 0, len(logs))
	for _, logEntry := range logs {
		protoLogs = append(protoLogs, logEntry.Proto())
	}

	log.Debug().
		Uint64("node_id", uint64(nodeID)).
		Int("log_count", len(logs)).
		Msg("Retrieved node traffic logs")

	return &v1.GetNodeTrafficLogsResponse{
		Logs: protoLogs,
	}, nil
}
