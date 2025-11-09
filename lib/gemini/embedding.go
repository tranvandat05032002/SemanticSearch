package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type contentPart struct {
	Text string `json:"text"`
}

type contentObj struct {
	Parts []contentPart `json:"parts"`
}

type embedRequest struct {
	Model   string      `json:"model,omitempty"`
	Content *contentObj `json:"content,omitempty"`
}

type embedResponseGeneric struct {
	Embeddings []struct {
		Embedding struct {
			Values []float64 `json:"values"`
		} `json:"embedding"`
	} `json:"embeddings"`

	Embedding struct {
		Values []float64 `json:"values"`
	} `json:"embedding"`

	Data []struct {
		Embedding []float64 `json:"embedding"`
	} `json:"data"`
}

// EmbedText: tạo embedding từ văn bản
func (c *Client) EmbedText(ctx context.Context, text string) ([]float32, error) {
	if text == "" {
		return nil, fmt.Errorf("empty text")
	}
	if c.apiKey == "" {
		return nil, fmt.Errorf("missing GEMINI_API_KEY")
	}

	// Body đúng định dạng Gemini yêu cầu
	reqBody := embedRequest{
		Content: &contentObj{
			Parts: []contentPart{{Text: text}},
		},
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	// Build URL (thêm ?key= nếu dùng API key)
	reqURL := c.url
	if c.useAPIKey {
		u, err := url.Parse(reqURL)
		if err != nil {
			return nil, err
		}
		q := u.Query()
		q.Set("key", c.apiKey)
		u.RawQuery = q.Encode()
		reqURL = u.String()
	}

	fmt.Println("➡️ Gemini request URL:", reqURL)

	req, err := http.NewRequestWithContext(ctx, "POST", reqURL, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Nếu không dùng API key (Bearer token mode)
	if !c.useAPIKey {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	fmt.Println("⬅️ Gemini status:", resp.StatusCode)
	if len(respBody) > 1000 {
		fmt.Println("⬅️ Gemini body (truncated):", string(respBody)[:1000])
	} else {
		fmt.Println("⬅️ Gemini body:", string(respBody))
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("gemini embed error: status %d body: %s", resp.StatusCode, string(respBody))
	}

	var parsed embedResponseGeneric
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, fmt.Errorf("invalid embed response: %w - body: %s", err, string(respBody))
	}

	var src []float64
	switch {
	case len(parsed.Embeddings) > 0 && len(parsed.Embeddings[0].Embedding.Values) > 0:
		src = parsed.Embeddings[0].Embedding.Values
	case len(parsed.Data) > 0 && len(parsed.Data[0].Embedding) > 0:
		src = parsed.Data[0].Embedding
	case len(parsed.Embedding.Values) > 0:
		src = parsed.Embedding.Values
	default:
		return nil, fmt.Errorf("no embedding returned, body: %s", string(respBody))
	}

	vec := make([]float32, len(src))
	for i, v := range src {
		vec[i] = float32(v)
	}
	return vec, nil
}
