package post

import (
	"Student-Management/database/elasticsearch"
	"context"

	mongo2 "Student-Management/database/mongo"
	mygemini "Student-Management/lib/gemini"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// OpenAI
//type Service struct {
//	oa   *myopenai.Client
//	idx  elasticsearch.SemanticIndex
//	post Post
//	DB   *mongo.Database
//}

// Gemini
type Service struct {
	oa   *mygemini.Client
	idx  elasticsearch.SemanticIndex
	post Post
	DB   *mongo.Database
}

type Result struct {
	PostID string   `json:"post_id"`
	Title  string   `json:"title"`
	Snip   string   `json:"snippet"`
	Tags   []string `json:"tags"`
	Score  float64  `json:"score"`
}

// NewService: khởi tạo service semantic search
func NewService(oa *mygemini.Client, idx *elasticsearch.SemanticIndex) *Service {
	return &Service{
		oa:   oa,
		idx:  *idx,
		post: Post{},
		DB:   mongo2.GetMongoDB(),
	}
}

func (s *Service) SearchSemantic(ctx context.Context, query string, k int) ([]Result, error) {
	// Gọi EmbedText từ wrapper OpenAI
	vec, err := s.oa.EmbedText(ctx, query)
	if err != nil {
		return nil, err
	}

	// Search KNN trên Elasticsearch
	hits, err := s.idx.SearchKNN(ctx, vec, k)
	if err != nil {
		return nil, err
	}

	if len(hits) == 0 {
		return []Result{}, nil
	}

	// Lấy danh sách _id từ kết quả ES
	ids := make([]primitive.ObjectID, 0, len(hits))
	idxMap := make(map[string]float64, len(hits)) // post_id -> score

	for _, h := range hits {
		id, err := primitive.ObjectIDFromHex(h.Doc.PostID)
		if err != nil {
			continue
		}
		ids = append(ids, id)
		idxMap[h.Doc.PostID] = h.Score
	}

	// Query lại Mongo để lấy Post đầy đủ
	posts, err := s.post.Find(s.DB, bson.M{
		"_id": bson.M{
			"$in": ids,
		},
	})
	if err != nil {
		return nil, err
	}

	// Build kết quả trả về
	res := make([]Result, 0, len(posts))
	for _, p := range posts {
		score := idxMap[p.ID.Hex()]
		res = append(res, Result{
			PostID: p.ID.Hex(),
			Title:  p.Title,
			Snip:   buildSnippet(p),
			Tags:   p.Tags,
			Score:  score,
		})
	}

	return res, nil
}

func buildSnippet(p Post) string {
	// làm snippet đơn giản: lấy 200 ký tự đầu content
	if len(p.Content) <= 200 {
		return p.Content
	}
	return p.Content[:200] + "..."
}
