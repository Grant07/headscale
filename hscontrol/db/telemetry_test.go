package db

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/stretchr/testify/require"
)

func TestStoreNIDConnectTelemetryFlowsPersistsQueryableRows(t *testing.T) {
	database, err := newSQLiteTestDB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, database.Close()) })

	capturedAt := time.Date(2026, 5, 20, 10, 0, 0, 0, time.UTC)
	uploadedAt := capturedAt.Add(time.Second)
	receivedAt := uploadedAt.Add(time.Second)

	err = database.StoreNIDConnectTelemetryFlows(
		types.NIDConnectTelemetryBatch{
			CapturedAt: capturedAt,
			UploadedAt: uploadedAt,
			ReceivedAt: receivedAt,
			RemoteAddr: "192.0.2.10:12345",
			Client: json.RawMessage(`{
				"nodeId":"106",
				"hostName":"24k-x360",
				"vpnIp":"100.64.0.38",
				"userLoginName":"grant.mosha@nida.go.tz",
				"loginServerHost":"hx.nidenv.giize.com"
			}`),
			Flows: []json.RawMessage{json.RawMessage(`{
				"flowId":"flow-1",
				"sourceIp":"100.64.0.38",
				"sourcePort":51234,
				"destinationIp":"172.19.114.156",
				"destinationPort":443,
				"protocol":"tcp",
				"firstSeenUtc":"2026-05-20T10:00:00Z",
				"lastSeenUtc":"2026-05-20T10:00:05Z",
				"lastActivityUtc":"2026-05-20T10:00:05Z",
				"durationMs":5000,
				"txBytes":216,
				"rxBytes":112,
				"totalBytesObserved":328,
				"observationCount":2,
				"actor":{"nodeId":"106","hostName":"24k-x360","vpnIp":"100.64.0.38","userLoginName":"grant.mosha@nida.go.tz"},
				"destination":{"kind":"routedSubnet","routePrefix":"172.19.114.0/24","hostName":"revproxy-2"}
			}`)},
		})
	require.NoError(t, err)

	var rows []types.NIDConnectTelemetryFlow
	require.NoError(t, database.DB.Find(&rows).Error)
	require.Len(t, rows, 1)

	row := rows[0]
	require.Equal(t, "flow-1", row.FlowID)
	require.Equal(t, "grant.mosha@nida.go.tz", row.ActorUserLoginName)
	require.Equal(t, "100.64.0.38", row.SourceIP)
	require.Equal(t, uint16(51234), row.SourcePort)
	require.Equal(t, "172.19.114.156", row.DestinationIP)
	require.Equal(t, uint16(443), row.DestinationPort)
	require.Equal(t, "tcp", row.Protocol)
	require.Equal(t, int64(5000), row.DurationMs)
	require.Equal(t, int64(328), row.TotalBytesObserved)
	require.Equal(t, "routedSubnet", row.DestinationKind)
	require.Equal(t, "172.19.114.0/24", row.DestinationRoutePrefix)
	require.JSONEq(t, `{"nodeId":"106","hostName":"24k-x360","vpnIp":"100.64.0.38","userLoginName":"grant.mosha@nida.go.tz","loginServerHost":"hx.nidenv.giize.com"}`, row.ClientJSON)
	require.Contains(t, row.FlowJSON, `"destinationIp":"172.19.114.156"`)
}
