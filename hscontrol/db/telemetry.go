package db

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/juanfont/headscale/hscontrol/types"
	"gorm.io/gorm"
)

func (hsdb *HSDatabase) StoreNIDConnectTelemetryFlows(batch types.NIDConnectTelemetryBatch) error {
	return hsdb.Write(func(tx *gorm.DB) error {
		return StoreNIDConnectTelemetryFlows(tx, batch)
	})
}

func StoreNIDConnectTelemetryFlows(tx *gorm.DB, batch types.NIDConnectTelemetryBatch) error {
	rows := make([]types.NIDConnectTelemetryFlow, 0, len(batch.Flows))
	for _, rawFlow := range batch.Flows {
		row, err := nidConnectTelemetryRow(batch, rawFlow)
		if err != nil {
			return err
		}

		rows = append(rows, row)
	}

	if len(rows) == 0 {
		return nil
	}

	if err := tx.Create(&rows).Error; err != nil {
		return fmt.Errorf("storing NIDConnect telemetry flows: %w", err)
	}

	return nil
}

func nidConnectTelemetryRow(
	batch types.NIDConnectTelemetryBatch,
	rawFlow json.RawMessage,
) (types.NIDConnectTelemetryFlow, error) {
	var client nidConnectTelemetryClient
	if len(batch.Client) > 0 {
		if err := json.Unmarshal(batch.Client, &client); err != nil {
			return types.NIDConnectTelemetryFlow{}, fmt.Errorf("parsing telemetry client: %w", err)
		}
	}

	var flow nidConnectTelemetryFlowWire
	if err := json.Unmarshal(rawFlow, &flow); err != nil {
		return types.NIDConnectTelemetryFlow{}, fmt.Errorf("parsing telemetry flow: %w", err)
	}

	return types.NIDConnectTelemetryFlow{
		ReceivedAt: batch.ReceivedAt,
		CapturedAt: batch.CapturedAt,
		UploadedAt: batch.UploadedAt,
		RemoteAddr: batch.RemoteAddr,

		ClientNodeID:          client.NodeID,
		ClientHostName:        client.HostName,
		ClientVpnIP:           client.VpnIP,
		ClientUserID:          client.UserID,
		ClientUserLoginName:   client.UserLoginName,
		ClientUserDisplayName: client.UserDisplayName,
		ClientLoginServerHost: client.LoginServerHost,

		FlowID:             flow.FlowID,
		SourceIP:           flow.SourceIP,
		SourcePort:         flow.SourcePort,
		DestinationIP:      flow.DestinationIP,
		DestinationPort:    flow.DestinationPort,
		Protocol:           flow.Protocol,
		FirstSeenAt:        flow.FirstSeenAt,
		LastSeenAt:         flow.LastSeenAt,
		LastActivityAt:     flow.LastActivityAt,
		DurationMs:         flow.DurationMs,
		TxBytes:            flow.TxBytes,
		RxBytes:            flow.RxBytes,
		TotalBytesObserved: flow.TotalBytesObserved,
		ObservationCount:   flow.ObservationCount,
		Final:              flow.Final,

		ActorNodeID:        flow.Actor.NodeID,
		ActorHostName:      flow.Actor.HostName,
		ActorVpnIP:         flow.Actor.VpnIP,
		ActorUserID:        flow.Actor.UserID,
		ActorUserLoginName: flow.Actor.UserLoginName,

		DestinationKind:          flow.Destination.Kind,
		DestinationRoutePrefix:   flow.Destination.RoutePrefix,
		DestinationNodeID:        flow.Destination.NodeID,
		DestinationHostName:      flow.Destination.HostName,
		DestinationUserID:        flow.Destination.UserID,
		DestinationUserLoginName: flow.Destination.UserLoginName,

		ClientJSON: string(batch.Client),
		FlowJSON:   string(rawFlow),
	}, nil
}

type nidConnectTelemetryClient struct {
	NodeID          string `json:"nodeId"`
	HostName        string `json:"hostName"`
	VpnIP           string `json:"vpnIp"`
	UserID          string `json:"userId"`
	UserLoginName   string `json:"userLoginName"`
	UserDisplayName string `json:"userDisplayName"`
	LoginServerHost string `json:"loginServerHost"`
}

type nidConnectTelemetryFlowWire struct {
	FlowID             string    `json:"flowId"`
	SourceIP           string    `json:"sourceIp"`
	SourcePort         uint16    `json:"sourcePort"`
	DestinationIP      string    `json:"destinationIp"`
	DestinationPort    uint16    `json:"destinationPort"`
	Protocol           string    `json:"protocol"`
	FirstSeenAt        time.Time `json:"firstSeenUtc"`
	LastSeenAt         time.Time `json:"lastSeenUtc"`
	LastActivityAt     time.Time `json:"lastActivityUtc"`
	DurationMs         int64     `json:"durationMs"`
	TxBytes            int64     `json:"txBytes"`
	RxBytes            int64     `json:"rxBytes"`
	TotalBytesObserved int64     `json:"totalBytesObserved"`
	ObservationCount   int64     `json:"observationCount"`
	Final              bool      `json:"final"`
	Actor              struct {
		NodeID        string `json:"nodeId"`
		HostName      string `json:"hostName"`
		VpnIP         string `json:"vpnIp"`
		UserID        string `json:"userId"`
		UserLoginName string `json:"userLoginName"`
	} `json:"actor"`
	Destination struct {
		Kind          string `json:"kind"`
		RoutePrefix   string `json:"routePrefix"`
		NodeID        string `json:"nodeId"`
		HostName      string `json:"hostName"`
		UserID        string `json:"userId"`
		UserLoginName string `json:"userLoginName"`
	} `json:"destination"`
}
