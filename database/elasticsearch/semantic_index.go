package elasticsearch

import (
	"Student-Management/collection"
	"Student-Management/logger"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/elastic/go-elasticsearch/v8"
	"go.uber.org/zap"
)

type SemanticIndex struct {
	client *elasticsearch.Client
	index  string
}

func NewSemanticIndex(client *elasticsearch.Client, index string) *SemanticIndex {
	return &SemanticIndex{client: client, index: index}
}

// Gọi 1 lần khi khởi tạo hệ thống (hoặc auto-check)
func (s *SemanticIndex) EnsureIndex(dims int) error {
	// 1. Kiểm tra index đã tồn tại chưa
	existsRes, err := s.client.Indices.Exists([]string{s.index})
	if err != nil {
		return fmt.Errorf("check index exists error: %w", err)
	}
	defer existsRes.Body.Close()

	if existsRes.StatusCode == 200 {
		// index exists
		logger.L().Info("index already exists", zap.String("index", s.index))
		return nil
	}

	// mapping tạo một index
	body := map[string]interface{}{
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"post_id":    map[string]interface{}{"type": "keyword"},
				"text":       map[string]interface{}{"type": "text"},
				"tags":       map[string]interface{}{"type": "keyword"},
				"created_at": map[string]interface{}{"type": "date"},
				"embedding": map[string]interface{}{ // Vector nhúng embedding cho tìm kiếm semantic
					"type":       "dense_vector", // định nghĩa trường dạng float
					"dims":       dims,           // Số chiều vector (ví dụ: 1536 hoặc 768)
					"index":      true,           // Tìm kiếm gần đúng (ANN)
					"similarity": "cosine",       // phương pháp đo độ tương đồng
				},
			},
		},
	}

	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(body)

	res, err := s.client.Indices.Create(s.index, s.client.Indices.Create.WithBody(&buf))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	// Nếu code 400 => cần đọc body xem có phải index đã tồn tại không
	if res.StatusCode == 400 {
		var e map[string]interface{}
		if err := json.NewDecoder(res.Body).Decode(&e); err == nil {
			if errType, _ := e["error"].(map[string]interface{})["type"].(string); errType == "resource_already_exists_exception" {
				// 👉 Index đã tồn tại, coi như OK
				return nil
			}
		}
		return fmt.Errorf("unexpected 400 when create index: %s", res.String())
	}

	if res.IsError() {
		// có thể index đã tồn tại → log warning, không coi là fatal
		logger.L().Warn("create index maybe failed (maybe exists)", zap.String("index", s.index), zap.String("res", res.String()))
	}

	return nil
}

func (s *SemanticIndex) IndexDoc(ctx context.Context, doc *collection.SemanticDoc) error {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(doc); err != nil {
		return err
	}

	res, err := s.client.Index(
		s.index,
		&buf,
		s.client.Index.WithContext(ctx),
		s.client.Index.WithDocumentID(doc.PostID),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("es index error: %s", res.String())
	}
	return nil
}

type SearchHit struct {
	Doc   *collection.SemanticDoc
	Score float64
}

// Tìm kiếm các vector gần nhất với vector truyền vào
func (s *SemanticIndex) SearchKNN(ctx context.Context, vector []float32, k int) ([]SearchHit, error) {
	vec64 := make([]float64, len(vector))
	for i, v := range vector {
		vec64[i] = float64(v)
	}

	body := map[string]interface{}{
		"size": k,
		"query": map[string]interface{}{
			"knn": map[string]interface{}{
				"embedding": map[string]interface{}{
					"vector":         vec64,
					"k":              k,
					"num_candidates": k * 10,
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(body); err != nil {
		return nil, err
	}

	res, err := s.client.Search(
		s.client.Search.WithContext(ctx),
		s.client.Search.WithIndex(s.index),
		s.client.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		// đọc body để debug
		var e map[string]interface{}
		_ = json.NewDecoder(res.Body).Decode(&e)
		return nil, fmt.Errorf("es search error status=%d body=%v", res.StatusCode, e)
	}

	var esResp struct {
		Hits struct {
			Hits []struct {
				Score  float64         `json:"_score"`
				Source json.RawMessage `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&esResp); err != nil {
		return nil, err
	}

	hits := make([]SearchHit, 0, len(esResp.Hits.Hits))
	for _, h := range esResp.Hits.Hits {
		var d collection.SemanticDoc
		if err := json.Unmarshal(h.Source, &d); err != nil {
			// log và continue
			logger.L().Warn("invalid doc source from es", zap.Error(err))
			continue
		}
		hits = append(hits, SearchHit{
			Doc:   &d,
			Score: h.Score,
		})
	}

	return hits, nil
}
