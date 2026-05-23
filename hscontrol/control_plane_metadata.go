package hscontrol

import (
	"encoding/json"
	"net/http"
)

type nidConnectControlPlaneMetadata struct {
	Name        string `json:"name"`
	LoginServer string `json:"loginServer"`
}

func (h *Headscale) NIDConnectControlPlaneMetadataHandler(
	writer http.ResponseWriter,
	req *http.Request,
) {
	if req.Method != http.MethodGet {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(writer).Encode(nidConnectControlPlaneMetadata{
		Name:        h.cfg.ControlPlaneName,
		LoginServer: h.cfg.ServerURL,
	})
}
