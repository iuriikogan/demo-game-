package handlers

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/pacanelegpt/backend/internal/config"
	"github.com/pacanelegpt/backend/internal/domain/odds"
	"github.com/pacanelegpt/backend/internal/domain/strategy"
	"github.com/pacanelegpt/backend/internal/service/vertex"
)

// Handler holds dependencies for API route handlers.
type Handler struct {
	cfg          *config.Config
	vertexClient *vertex.Client
}

// NewHandler initializes a new API Handler instance.
func NewHandler(cfg *config.Config, vertexClient *vertex.Client) *Handler {
	return &Handler{
		cfg:          cfg,
		vertexClient: vertexClient,
	}
}

// SportsOddsResponse wraps the mathematical calculation and Vertex AI Gemini 3.1 analysis.
type SportsOddsResponse struct {
	Analysis *odds.SportsBetAnalysis `json:"analysis"`
	AIInsight string                  `json:"ai_insight"`
}

// CardStrategyResponse wraps card game strategy analysis and AI recommendations.
type CardStrategyResponse struct {
	Analysis *strategy.CardGameAnalysis `json:"analysis"`
	AIAdvice string                     `json:"ai_advice"`
}

// ChatRequest represents an incoming prompt to pacaneleGPT assistant.
type ChatRequest struct {
	Prompt      string `json:"prompt"`
	UseProModel bool   `json:"use_pro_model"`
}

// ChatResponse represents the assistant's AI response.
type ChatResponse struct {
	Answer string `json:"answer"`
}

// Healthz handles liveness/readiness probes.
func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "pacanelegpt-backend"})
}

// AnalyzeSportsOdds handles sports odds evaluation.
func (h *Handler) AnalyzeSportsOdds(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req odds.SportsBetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request payload: %v", err), http.StatusBadRequest)
		return
	}

	analysis, err := odds.CalculateSportsOdds(req)
	if err != nil {
		http.Error(w, fmt.Sprintf("Odds calculation error: %v", err), http.StatusBadRequest)
		return
	}

	prompt := fmt.Sprintf("Evaluate this sports bet: Match: %s, Sport: %s, Offered Odds: %.2f, Estimated Prob: %.2f, Calculated EV: %.4f, Risk Rating: %s. Provide a 2-sentence sharp bettor recommendation.",
		req.MatchName, req.Sport, req.DecimalOdds, req.EstimatedProb, analysis.ExpectedValue, analysis.RiskRating)

	aiInsight, err := h.vertexClient.GenerateBettingAdvice(r.Context(), prompt, false)
	if err != nil {
		aiInsight = fmt.Sprintf("AI Analysis unavailable: %v", err)
	}

	resp := SportsOddsResponse{
		Analysis:  analysis,
		AIInsight: aiInsight,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// AnalyzeCardGame handles Blackjack and Baccarat strategy requests.
func (h *Handler) AnalyzeCardGame(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req strategy.CardGameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request payload: %v", err), http.StatusBadRequest)
		return
	}

	userTier := r.Header.Get("X-User-Tier")
	if userTier == "" {
		userTier = "basic"
	}

	// Basic Tier Gating: Restrict High-Value Games like Baccarat
	if userTier == "basic" && strings.ToLower(req.GameType) == "baccarat" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"error":            "restricted_game",
			"message":          "Jocurile de valoare înaltă precum Baccarat sunt disponibile exclusiv în pachetul Pro. Treci la Pro pentru acces complet!",
			"upgrade_required": true,
		})
		return
	}

	analysis, err := strategy.AnalyzeCardGame(req)
	if err != nil {
		http.Error(w, fmt.Sprintf("Card game strategy error: %v", err), http.StatusBadRequest)
		return
	}

	prompt := fmt.Sprintf("Card Game: %s, Recommended Action: %s, House Edge: %.4f, Explanation: %s. Give a concise summary of the optimal play strategy.",
		req.GameType, analysis.RecommendedAction, analysis.HouseEdge, analysis.Explanation)

	aiAdvice, err := h.vertexClient.GenerateBettingAdvice(r.Context(), prompt, false)
	if err != nil {
		aiAdvice = fmt.Sprintf("AI Strategy Advice unavailable: %v", err)
	}

	resp := CardStrategyResponse{
		Analysis: analysis,
		AIAdvice: aiAdvice,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// Chat handles general pacaneleGPT assistant queries.
func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request payload: %v", err), http.StatusBadRequest)
		return
	}

	answer, err := h.vertexClient.GenerateBettingAdvice(r.Context(), req.Prompt, req.UseProModel)
	if err != nil {
		http.Error(w, fmt.Sprintf("Vertex AI generation error: %v", err), http.StatusInternalServerError)
		return
	}

	resp := ChatResponse{
		Answer: answer,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// VisionRequest represents an image upload request for multimodal Gemini 3.1 analysis.
type VisionRequest struct {
	ImageBase64 string `json:"image_base64"` // Base64 encoded JPEG/PNG image or data URL
	MimeType    string `json:"mime_type"`    // e.g., "image/jpeg", "image/png"
	Prompt      string `json:"prompt"`       // Optional user prompt
}

// VisionResponse represents the result of the vision analysis.
type VisionResponse struct {
	Analysis string `json:"analysis"`
}

// AnalyzeBoardImage handles multimodal image upload and recognition for gambling boards/slips.
func (h *Handler) AnalyzeBoardImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req VisionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request payload: %v", err), http.StatusBadRequest)
		return
	}

	userTier := r.Header.Get("X-User-Tier")
	if userTier == "" {
		userTier = "basic"
	}

	photoCountStr := r.Header.Get("X-Session-Photos")
	var photoCount int
	_, _ = fmt.Sscanf(photoCountStr, "%d", &photoCount)

	// Basic Tier Gating: Restrict photo processing to max 3 photos
	if userTier == "basic" && photoCount >= 3 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"error":            "tier_limit_exceeded",
			"message":          "Ai atins limita de 3 poze pe sesiune pentru Contul Basic. Treci la Pro pentru scanări nelimitate de tabelă!",
			"upgrade_required": true,
		})
		return
	}

	if req.ImageBase64 == "" {
		http.Error(w, "image_base64 payload cannot be empty", http.StatusBadRequest)
		return
	}

	// Extract base64 content if provided as data URL (e.g. data:image/jpeg;base64,...)
	b64Data := req.ImageBase64
	if idx := strings.Index(b64Data, ","); idx != -1 {
		if req.MimeType == "" {
			header := b64Data[:idx]
			if strings.Contains(header, "image/png") {
				req.MimeType = "image/png"
			} else {
				req.MimeType = "image/jpeg"
			}
		}
		b64Data = b64Data[idx+1:]
	}

	imgBytes, err := base64.StdEncoding.DecodeString(b64Data)
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid base64 image data: %v", err), http.StatusBadRequest)
		return
	}

	if len(imgBytes) > 10*1024*1024 {
		http.Error(w, "Image exceeds maximum allowed size of 10MB", http.StatusBadRequest)
		return
	}

	analysis, err := h.vertexClient.GenerateMultimodalAdvice(r.Context(), imgBytes, req.MimeType, req.Prompt)
	if err != nil {
		http.Error(w, fmt.Sprintf("Vision analysis error: %v", err), http.StatusInternalServerError)
		return
	}

	resp := VisionResponse{
		Analysis: analysis,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
