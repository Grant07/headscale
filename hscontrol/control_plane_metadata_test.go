package hscontrol

import (
	"net/http"
	"net/http/httptest"
	"testing"

	grpcRuntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNIDConnectControlPlaneMetadataHandlerReturnsConfiguredName(t *testing.T) {
	h := &Headscale{
		cfg: &types.Config{
			ServerURL:        "https://hx.nidenv.giize.com",
			ControlPlaneName: "NIDConnect Primary",
		},
		authProvider: NewAuthProviderWeb("https://hx.nidenv.giize.com"),
	}

	req := httptest.NewRequest(http.MethodGet, "/.well-known/nidconnect/control-plane.json", nil)
	rec := httptest.NewRecorder()

	h.NIDConnectControlPlaneMetadataHandler(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{
		"name":"NIDConnect Primary",
		"loginServer":"https://hx.nidenv.giize.com"
	}`, rec.Body.String())
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
}

func TestNIDConnectControlPlaneMetadataRouteIsPublic(t *testing.T) {
	h := &Headscale{
		cfg: &types.Config{
			ServerURL:        "https://backup.nidenv.giize.com",
			ControlPlaneName: "NIDConnect Backup",
		},
		authProvider: NewAuthProviderWeb("https://backup.nidenv.giize.com"),
	}
	router := h.createRouter(grpcRuntime.NewServeMux())
	req := httptest.NewRequest(http.MethodGet, "/.well-known/nidconnect/control-plane.json", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "NIDConnect Backup")
}
