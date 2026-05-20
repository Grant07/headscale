package types

import (
	"encoding/json"
	"time"
)

type NIDConnectTelemetryBatch struct {
	CapturedAt time.Time
	UploadedAt time.Time
	ReceivedAt time.Time
	RemoteAddr string
	Client     json.RawMessage
	Flows      []json.RawMessage
}

type NIDConnectTelemetryFlow struct {
	ID uint64 `gorm:"primary_key"`

	ReceivedAt time.Time
	CapturedAt time.Time
	UploadedAt time.Time
	RemoteAddr string

	ClientNodeID          string
	ClientHostName        string
	ClientVpnIP           string
	ClientUserID          string
	ClientUserLoginName   string
	ClientUserDisplayName string
	ClientLoginServerHost string

	FlowID             string
	SourceIP           string
	SourcePort         uint16
	DestinationIP      string
	DestinationPort    uint16
	Protocol           string
	FirstSeenAt        time.Time
	LastSeenAt         time.Time
	LastActivityAt     time.Time
	DurationMs         int64
	TxBytes            int64
	RxBytes            int64
	TotalBytesObserved int64
	ObservationCount   int64
	Final              bool

	ActorNodeID        string
	ActorHostName      string
	ActorVpnIP         string
	ActorUserID        string
	ActorUserLoginName string

	DestinationKind          string
	DestinationRoutePrefix   string
	DestinationNodeID        string
	DestinationHostName      string
	DestinationUserID        string
	DestinationUserLoginName string

	ClientJSON string
	FlowJSON   string
}

func (NIDConnectTelemetryFlow) TableName() string {
	return "nidconnect_telemetry_flows"
}
