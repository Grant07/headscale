package types

import (
	"time"

	v1 "github.com/juanfont/headscale/gen/go/headscale/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// NodeTrafficStats stores aggregate traffic statistics for a node.
type NodeTrafficStats struct {
	ID          uint64 `gorm:"primary_key"`
	NodeID      NodeID `gorm:"index:idx_node_traffic_stats_node_id;not null"`
	Node        *Node  `gorm:"constraint:OnDelete:CASCADE;"`
	TotalTxBytes uint64
	TotalRxBytes uint64
	LastUpdated  time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}

// NodeTrafficLog stores detailed directional traffic logs.
// Logs are aggregated per reporting cycle per unique destination IP.
type NodeTrafficLog struct {
	ID            uint64 `gorm:"primary_key"`
	NodeID        NodeID `gorm:"index:idx_node_traffic_logs_node_id;index:idx_node_traffic_logs_timestamp;not null"`
	Node          *Node  `gorm:"constraint:OnDelete:CASCADE;"`
	SourceIP      string `gorm:"type:varchar(45);not null"` // IPv4 or IPv6 address
	DestinationIP string `gorm:"type:varchar(45);not null;index:idx_node_traffic_logs_dest_ip"` // IPv4 or IPv6 address
	BytesSent     uint64
	BytesReceived uint64
	Timestamp     time.Time `gorm:"index:idx_node_traffic_logs_timestamp;not null"`

	CreatedAt time.Time
}

// Proto converts NodeTrafficStats to protobuf message.
func (stats *NodeTrafficStats) Proto() *v1.NodeTrafficStats {
	return &v1.NodeTrafficStats{
		NodeId:       uint64(stats.NodeID),
		TotalTxBytes: stats.TotalTxBytes,
		TotalRxBytes: stats.TotalRxBytes,
		LastUpdated:  timestamppb.New(stats.LastUpdated),
	}
}

// Proto converts NodeTrafficLog to protobuf message.
func (log *NodeTrafficLog) Proto() *v1.NodeTrafficLog {
	return &v1.NodeTrafficLog{
		NodeId:        uint64(log.NodeID),
		SourceIp:      log.SourceIP,
		DestinationIp: log.DestinationIP,
		BytesSent:     log.BytesSent,
		BytesReceived: log.BytesReceived,
		Timestamp:     timestamppb.New(log.Timestamp),
	}
}
