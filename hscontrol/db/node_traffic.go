package db

import (
	"fmt"
	"time"

	"github.com/juanfont/headscale/hscontrol/types"
	"gorm.io/gorm"
)

// GetNodeTrafficStats retrieves the traffic statistics for a given node.
func (hsdb *HSDatabase) GetNodeTrafficStats(nodeID types.NodeID) (*types.NodeTrafficStats, error) {
	return Read(hsdb.DB, func(rx *gorm.DB) (*types.NodeTrafficStats, error) {
		return GetNodeTrafficStats(rx, nodeID)
	})
}

// GetNodeTrafficStats retrieves the traffic statistics for a given node.
func GetNodeTrafficStats(tx *gorm.DB, nodeID types.NodeID) (*types.NodeTrafficStats, error) {
	var stats types.NodeTrafficStats
	err := tx.Where("node_id = ?", nodeID).First(&stats).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// Return empty stats if not found
			return &types.NodeTrafficStats{
				NodeID:       nodeID,
				TotalTxBytes: 0,
				TotalRxBytes: 0,
				LastUpdated:  time.Now(),
			}, nil
		}
		return nil, fmt.Errorf("getting node traffic stats: %w", err)
	}

	return &stats, nil
}

// UpsertNodeTrafficStats updates or inserts traffic statistics for a node.
func (hsdb *HSDatabase) UpsertNodeTrafficStats(nodeID types.NodeID, txBytes, rxBytes uint64) error {
	return hsdb.Write(func(tx *gorm.DB) error {
		return UpsertNodeTrafficStats(tx, nodeID, txBytes, rxBytes)
	})
}

// UpsertNodeTrafficStats updates or inserts traffic statistics for a node.
func UpsertNodeTrafficStats(tx *gorm.DB, nodeID types.NodeID, txBytes, rxBytes uint64) error {
	var stats types.NodeTrafficStats
	err := tx.Where("node_id = ?", nodeID).First(&stats).Error

	now := time.Now()

	if err == gorm.ErrRecordNotFound {
		// Create new record
		stats = types.NodeTrafficStats{
			NodeID:       nodeID,
			TotalTxBytes: txBytes,
			TotalRxBytes: rxBytes,
			LastUpdated:  now,
		}
		return tx.Create(&stats).Error
	} else if err != nil {
		return fmt.Errorf("finding existing traffic stats: %w", err)
	}

	// Update existing record
	stats.TotalTxBytes = txBytes
	stats.TotalRxBytes = rxBytes
	stats.LastUpdated = now

	return tx.Save(&stats).Error
}

// InsertNodeTrafficLogs inserts multiple traffic log entries for a node.
func (hsdb *HSDatabase) InsertNodeTrafficLogs(logs []types.NodeTrafficLog) error {
	return hsdb.Write(func(tx *gorm.DB) error {
		return InsertNodeTrafficLogs(tx, logs)
	})
}

// InsertNodeTrafficLogs inserts multiple traffic log entries for a node.
func InsertNodeTrafficLogs(tx *gorm.DB, logs []types.NodeTrafficLog) error {
	if len(logs) == 0 {
		return nil
	}

	// Batch insert for efficiency
	return tx.CreateInBatches(logs, 100).Error
}

// GetNodeTrafficLogs retrieves traffic logs for a node with optional filters.
func (hsdb *HSDatabase) GetNodeTrafficLogs(
	nodeID types.NodeID,
	startTime *time.Time,
	endTime *time.Time,
	destinationIP *string,
	limit int,
) ([]types.NodeTrafficLog, error) {
	return Read(hsdb.DB, func(rx *gorm.DB) ([]types.NodeTrafficLog, error) {
		return GetNodeTrafficLogs(rx, nodeID, startTime, endTime, destinationIP, limit)
	})
}

// GetNodeTrafficLogs retrieves traffic logs for a node with optional filters.
func GetNodeTrafficLogs(
	tx *gorm.DB,
	nodeID types.NodeID,
	startTime *time.Time,
	endTime *time.Time,
	destinationIP *string,
	limit int,
) ([]types.NodeTrafficLog, error) {
	var logs []types.NodeTrafficLog

	query := tx.Where("node_id = ?", nodeID)

	if startTime != nil {
		query = query.Where("timestamp >= ?", *startTime)
	}

	if endTime != nil {
		query = query.Where("timestamp <= ?", *endTime)
	}

	if destinationIP != nil && *destinationIP != "" {
		query = query.Where("destination_ip = ?", *destinationIP)
	}

	// Order by timestamp descending (most recent first)
	query = query.Order("timestamp DESC")

	if limit > 0 {
		query = query.Limit(limit)
	} else {
		// Default limit to prevent excessive queries
		query = query.Limit(1000)
	}

	err := query.Find(&logs).Error
	if err != nil {
		return nil, fmt.Errorf("getting node traffic logs: %w", err)
	}

	return logs, nil
}

// DeleteOldTrafficLogs removes traffic logs older than the specified duration.
// This can be used for data retention policies.
func (hsdb *HSDatabase) DeleteOldTrafficLogs(olderThan time.Duration) (int64, error) {
	return Write(hsdb.DB, func(tx *gorm.DB) (int64, error) {
		return DeleteOldTrafficLogs(tx, olderThan)
	})
}

// DeleteOldTrafficLogs removes traffic logs older than the specified duration.
func DeleteOldTrafficLogs(tx *gorm.DB, olderThan time.Duration) (int64, error) {
	cutoffTime := time.Now().Add(-olderThan)

	result := tx.Where("timestamp < ?", cutoffTime).Delete(&types.NodeTrafficLog{})
	if result.Error != nil {
		return 0, fmt.Errorf("deleting old traffic logs: %w", result.Error)
	}

	return result.RowsAffected, nil
}
