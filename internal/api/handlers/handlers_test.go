package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pacanelegpt/backend/internal/config"
	"github.com/pacanelegpt/backend/internal/domain/strategy"
)

func TestBasicTier_RestrictsBaccarat(t *testing.T) {
	cfg := &config.Config{
		ProjectID:        "test-project",
		Location:         "europe-west3",
		GeminiFlashModel: "gemini-3.1-flash",
	}

	h := NewHandler(cfg, nil)

	reqBody, _ := json.Marshal(strategy.CardGameRequest{
		GameType:    "baccarat",
		BaccaratBet: "banker",
	})

	req := httptest.NewRequest("POST", "/api/v1/strategy/card-game", bytes.NewBuffer(reqBody))
	req.Header.Set("X-User-Tier", "basic")
	w := httptest.NewRecorder()

	h.AnalyzeCardGame(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status 403 Forbidden for Baccarat on Basic tier, got %d", w.Code)
	}
}

func TestBasicTier_RestrictsPhotoLimit(t *testing.T) {
	cfg := &config.Config{
		ProjectID:        "test-project",
		Location:         "europe-west3",
		GeminiFlashModel: "gemini-3.1-flash",
	}

	h := NewHandler(cfg, nil)

	reqBody, _ := json.Marshal(VisionRequest{
		ImageBase64: "dGVzdCBpbWFnZSBkYXRh",
		MimeType:    "image/jpeg",
	})

	req := httptest.NewRequest("POST", "/api/v1/vision/analyze", bytes.NewBuffer(reqBody))
	req.Header.Set("X-User-Tier", "basic")
	req.Header.Set("X-Session-Photos", "3")
	w := httptest.NewRecorder()

	h.AnalyzeBoardImage(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status 403 Forbidden for 4th photo on Basic tier, got %d", w.Code)
	}
}
