package hscontrol

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	grpcRuntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNIDConnectTelemetryHandlerAcceptsAndStoresBatch(t *testing.T) {
	h := createTestApp(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/telemetry/flows", strings.NewReader(validTelemetryPayload()))
	req.RemoteAddr = "192.0.2.10:12345"
	rec := httptest.NewRecorder()

	h.NIDConnectTelemetryHandler(rec, req)

	require.Equal(t, http.StatusAccepted, rec.Code)
	assert.JSONEq(t, `{"accepted":true,"flows":1}`, rec.Body.String())

	var rows []types.NIDConnectTelemetryFlow
	require.NoError(t, h.state.DB().DB.Find(&rows).Error)
	require.Len(t, rows, 1)
	assert.Equal(t, "192.0.2.10:12345", rows[0].RemoteAddr)
	assert.Equal(t, "flow-1", rows[0].FlowID)
	assert.Equal(t, "grant.mosha@nida.go.tz", rows[0].ActorUserLoginName)
	assert.Equal(t, "172.19.114.156", rows[0].DestinationIP)
}

func TestNIDConnectTelemetryHandlerRejectsEmptyFlows(t *testing.T) {
	h := &Headscale{authProvider: NewAuthProviderWeb("https://hx.nidenv.giize.com")}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/telemetry/flows", strings.NewReader(`{
		"capturedAtUtc":"2026-05-20T10:00:00Z",
		"uploadedAtUtc":"2026-05-20T10:00:01Z",
		"client":{"nodeId":"106"},
		"flows":[]
	}`))
	rec := httptest.NewRecorder()

	h.NIDConnectTelemetryHandler(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestNIDConnectTelemetryHandlerRejectsInvalidJSON(t *testing.T) {
	h := &Headscale{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/telemetry/flows", strings.NewReader(`{`))
	rec := httptest.NewRecorder()

	h.NIDConnectTelemetryHandler(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestNIDConnectTelemetryHandlerRejectsWrongMethod(t *testing.T) {
	h := &Headscale{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/telemetry/flows", nil)
	rec := httptest.NewRecorder()

	h.NIDConnectTelemetryHandler(rec, req)

	require.Equal(t, http.StatusMethodNotAllowed, rec.Code)
}

func TestNIDConnectTelemetryRouteIsProtectedByAPIMiddleware(t *testing.T) {
	h := &Headscale{
		cfg:          &types.Config{},
		authProvider: NewAuthProviderWeb("https://hx.nidenv.giize.com"),
	}
	router := h.createRouter(grpcRuntime.NewServeMux())
	req := httptest.NewRequest(http.MethodPost, "/api/v1/telemetry/flows", strings.NewReader(validTelemetryPayload()))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func validTelemetryPayload() string {
	return `{
		"capturedAtUtc":"2026-05-20T10:00:00Z",
		"uploadedAtUtc":"2026-05-20T10:00:01Z",
		"client":{
			"daemonVersion":"1.0.0",
			"nodeId":"106",
			"hostName":"24k-x360",
			"vpnIp":"100.64.0.38",
			"userLoginName":"grant.mosha@nida.go.tz",
			"loginServerHost":"hx.nidenv.giize.com"
		},
		"flows":[{
			"flowId":"flow-1",
			"sourceIp":"100.64.0.38",
			"sourcePort":51234,
			"destinationIp":"172.19.114.156",
			"destinationPort":80,
			"protocol":"tcp",
			"firstSeenUtc":"2026-05-20T10:00:00Z",
			"lastSeenUtc":"2026-05-20T10:00:01Z",
			"lastActivityUtc":"2026-05-20T10:00:01Z",
			"durationMs":1000,
			"txBytes":216,
			"rxBytes":112,
			"totalBytesObserved":328,
			"observationCount":1,
			"actor":{"userLoginName":"grant.mosha@nida.go.tz"},
			"destination":{"kind":"routedSubnet","routePrefix":"172.19.114.0/24"}
		}]
	}`
}
