package hscontrol

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/rs/zerolog/log"
)

type nidConnectTelemetryEnvelope struct {
	CapturedAtUTC time.Time         `json:"capturedAtUtc"`
	UploadedAtUTC time.Time         `json:"uploadedAtUtc"`
	Client        json.RawMessage   `json:"client"`
	Flows         []json.RawMessage `json:"flows"`
}

type nidConnectTelemetryResponse struct {
	Accepted bool `json:"accepted"`
	Flows    int  `json:"flows"`
}

func (h *Headscale) NIDConnectTelemetryHandler(
	writer http.ResponseWriter,
	req *http.Request,
) {
	if req.Method != http.MethodPost {
		httpError(writer, errMethodNotAllowed)
		return
	}

	req.Body = http.MaxBytesReader(writer, req.Body, 4*1024*1024)
	defer req.Body.Close()

	var batch nidConnectTelemetryEnvelope
	decoder := json.NewDecoder(req.Body)
	if err := decoder.Decode(&batch); err != nil {
		httpError(writer, NewHTTPError(http.StatusBadRequest, "invalid telemetry payload", err))
		return
	}

	if err := validateNIDConnectTelemetryEnvelope(batch); err != nil {
		httpError(writer, NewHTTPError(http.StatusBadRequest, err.Error(), err))
		return
	}

	if h.state == nil || h.state.DB() == nil {
		httpError(writer, NewHTTPError(
			http.StatusServiceUnavailable,
			"telemetry database is not available",
			errors.New("telemetry database is not available")))
		return
	}

	if err := h.state.DB().StoreNIDConnectTelemetryFlows(types.NIDConnectTelemetryBatch{
		CapturedAt: batch.CapturedAtUTC,
		UploadedAt: batch.UploadedAtUTC,
		ReceivedAt: time.Now().UTC(),
		RemoteAddr: req.RemoteAddr,
		Client:     batch.Client,
		Flows:      batch.Flows,
	}); err != nil {
		httpError(writer, NewHTTPError(http.StatusInternalServerError, "failed to store telemetry", err))
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(writer).Encode(nidConnectTelemetryResponse{
		Accepted: true,
		Flows:    len(batch.Flows),
	}); err != nil {
		log.Error().Err(err).Msg("writing NIDConnect telemetry response failed")
	}
}

func validateNIDConnectTelemetryEnvelope(batch nidConnectTelemetryEnvelope) error {
	if batch.CapturedAtUTC.IsZero() {
		return errors.New("capturedAtUtc is required")
	}
	if batch.UploadedAtUTC.IsZero() {
		return errors.New("uploadedAtUtc is required")
	}
	if len(batch.Flows) == 0 {
		return errors.New("flows must not be empty")
	}

	return nil
}
