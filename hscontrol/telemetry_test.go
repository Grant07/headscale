package hscontrol

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	grpcRuntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNIDConnectTelemetryHandlerAcceptsAndStoresBatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "telemetry", "flows.jsonl")
	t.Setenv("HEADSCALE_NIDCONNECT_TELEMETRY_PATH", path)
	h := &Headscale{
		cfg:          &types.Config{},
		authProvider: NewAuthProviderWeb("https://hx.nidenv.giize.com"),
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/telemetry/flows", strings.NewReader(validTelemetryPayload()))
	req.RemoteAddr = "192.0.2.10:12345"
	rec := httptest.NewRecorder()

	h.NIDConnectTelemetryHandler(rec, req)

	require.Equal(t, http.StatusAccepted, rec.Code)
	assert.JSONEq(t, `{"accepted":true,"flows":1}`, rec.Body.String())

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	require.Len(t, lines, 1)

	var stored map[string]any
	require.NoError(t, json.Unmarshal([]byte(lines[0]), &stored))
	assert.Equal(t, "192.0.2.10:12345", stored["remoteAddr"])
	assert.NotNil(t, stored["receivedAtUtc"])
	assert.NotNil(t, stored["batch"])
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

func TestNIDConnectTelemetryHandlerWritesOwnerOnlyFilesOnUnix(t *testing.T) {
	if !isUnixForTelemetryTest() {
		t.Skip("Unix file mode assertions only apply on Unix")
	}

	dir := filepath.Join(t.TempDir(), "telemetry")
	path := filepath.Join(dir, "flows.jsonl")
	t.Setenv("HEADSCALE_NIDCONNECT_TELEMETRY_PATH", path)
	h := &Headscale{}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/telemetry/flows", strings.NewReader(validTelemetryPayload()))
	rec := httptest.NewRecorder()

	h.NIDConnectTelemetryHandler(rec, req)

	require.Equal(t, http.StatusAccepted, rec.Code)
	assert.Equal(t, os.FileMode(0o700), mustMode(t, dir).Perm())
	assert.Equal(t, os.FileMode(0o600), mustMode(t, path).Perm())
}

func TestNIDConnectTelemetryPathDefaultsBesideSQLiteDatabase(t *testing.T) {
	dir := t.TempDir()
	h := &Headscale{
		cfg: &types.Config{
			Database: types.DatabaseConfig{
				Type: types.DatabaseSqlite,
				Sqlite: types.SqliteConfig{
					Path: filepath.Join(dir, "headscale.db"),
				},
			},
		},
	}

	assert.Equal(t, filepath.Join(dir, "nidconnect-telemetry", "flows.jsonl"), h.nidConnectTelemetryPath())
}

func TestNIDConnectTelemetryRouteIsProtectedByAPIMiddleware(t *testing.T) {
	path := filepath.Join(t.TempDir(), "flows.jsonl")
	t.Setenv("HEADSCALE_NIDCONNECT_TELEMETRY_PATH", path)
	h := &Headscale{
		cfg:          &types.Config{},
		authProvider: NewAuthProviderWeb("https://hx.nidenv.giize.com"),
	}
	router := h.createRouter(grpcRuntime.NewServeMux())
	req := httptest.NewRequest(http.MethodPost, "/api/v1/telemetry/flows", strings.NewReader(validTelemetryPayload()))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	_, err := os.Stat(path)
	require.True(t, os.IsNotExist(err))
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

func isUnixForTelemetryTest() bool {
	return os.PathSeparator == '/'
}

func mustMode(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	require.NoError(t, err)
	return info.Mode()
}
