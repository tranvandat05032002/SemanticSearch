package gemini

import (
	"Student-Management/config"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	apiKey    string
	url       string
	http      *http.Client
	useAPIKey bool
}

func InitGemini(cfg *config.Config) *Client {
	apiKey := cfg.GeminiAPIKey
	if apiKey == "" {
		return nil
	}
	embedURL := cfg.GeminiEmbeddingURL
	if embedURL == "" {
		// mặc định endpoint (nếu bạn dùng Generative Language public endpoint)
		embedURL = "https://generativelanguage.googleapis.com/v1/models/gemini-embedding-1.0:embedText"
	}

	useAPIKey := false
	// nếu biến GEMINI_USE_API_KEY=true thì dùng query param ?key=
	if strings.ToLower(cfg.GeminiUseAPIKey) == "true" {
		useAPIKey = true
	}
	return &Client{
		apiKey: apiKey,
		url:    embedURL,
		http: &http.Client{
			Timeout: 15 * time.Second,
		},
		useAPIKey: useAPIKey,
	}
}
