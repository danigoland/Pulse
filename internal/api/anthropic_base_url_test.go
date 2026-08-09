package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rcourtman/pulse-go-rewrite/internal/config"
	"github.com/stretchr/testify/require"
)

func TestAISettingsHandler_AnthropicBaseURL_round_trips(t *testing.T) {
	// Given
	tmp := t.TempDir()
	persistence := config.NewConfigPersistence(tmp)
	handler := newTestAISettingsHandler(&config.Config{DataPath: tmp}, persistence, nil)
	body, err := json.Marshal(AISettingsUpdateRequest{
		AnthropicAPIKey:  ptr("test-key"),
		AnthropicBaseURL: ptr("https://api.meta.ai/"),
	})
	require.NoError(t, err)

	// When
	req := newLoopbackRequest(http.MethodPut, "/api/settings/ai/update", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	handler.HandleUpdateAISettings(rec, req)

	// Then
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var response AISettingsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
	require.Equal(t, "https://api.meta.ai", response.AnthropicBaseURL)
	reopened, err := config.NewConfigPersistence(tmp).LoadAIConfig()
	require.NoError(t, err)
	require.Equal(t, "https://api.meta.ai", reopened.AnthropicBaseURL)
}

func TestAISettingsHandler_AnthropicBaseURL_rejects_credentials_in_url(t *testing.T) {
	// Given
	tmp := t.TempDir()
	persistence := config.NewConfigPersistence(tmp)
	handler := newTestAISettingsHandler(&config.Config{DataPath: tmp}, persistence, nil)
	badBody, err := json.Marshal(AISettingsUpdateRequest{
		AnthropicBaseURL: ptr("https://user:secret@api.meta.ai"),
	})
	require.NoError(t, err)

	// When
	badReq := newLoopbackRequest(http.MethodPut, "/api/settings/ai/update", bytes.NewReader(badBody))
	badRec := httptest.NewRecorder()
	handler.HandleUpdateAISettings(badRec, badReq)

	// Then
	require.Equal(t, http.StatusBadRequest, badRec.Code)
	require.Contains(t, badRec.Body.String(), "anthropic_base_url")
}
