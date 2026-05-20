package hscontrol

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/rs/zerolog/log"
)

const nidConnectTelemetryPathEnv = "HEADSCALE_NIDCONNECT_TELEMETRY_PATH"

type nidConnectTelemetryEnvelope struct {
	CapturedAtUTC time.Time         `json:"capturedAtUtc"`
	UploadedAtUTC time.Time         `json:"uploadedAtUtc"`
	Client        map[string]any    `json:"client"`
	Flows         []json.RawMessage `json:"flows"`
}

type nidConnectTelemetryRecord struct {
	ReceivedAtUTC time.Time                   `json:"receivedAtUtc"`
	RemoteAddr    string                      `json:"remoteAddr"`
	Batch         nidConnectTelemetryEnvelope `json:"batch"`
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

	record := nidConnectTelemetryRecord{
		ReceivedAtUTC: time.Now().UTC(),
		RemoteAddr:    req.RemoteAddr,
		Batch:         batch,
	}

	if err := h.appendNIDConnectTelemetry(record); err != nil {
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

func (h *Headscale) appendNIDConnectTelemetry(record nidConnectTelemetryRecord) error {
	path := h.nidConnectTelemetryPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := file.Chmod(0o600); err != nil {
		return err
	}

	if err := json.NewEncoder(file).Encode(record); err != nil {
		return err
	}

	return nil
}

func (h *Headscale) nidConnectTelemetryPath() string {
	if path := os.Getenv(nidConnectTelemetryPathEnv); path != "" {
		return path
	}

	if h != nil && h.cfg != nil &&
		h.cfg.Database.Type == types.DatabaseSqlite &&
		h.cfg.Database.Sqlite.Path != "" {
		return filepath.Join(
			filepath.Dir(h.cfg.Database.Sqlite.Path),
			"nidconnect-telemetry",
			"flows.jsonl")
	}

	return filepath.Join("nidconnect-telemetry", "flows.jsonl")
}
