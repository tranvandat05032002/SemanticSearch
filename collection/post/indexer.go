package post

import (
	"Student-Management/collection"
	"Student-Management/database/elasticsearch"
	"Student-Management/database/mongo"
	mygemini "Student-Management/lib/gemini"
	"Student-Management/logger"
	"context"
	"fmt"
	"go.mongodb.org/mongo-driver/bson"
	"go.uber.org/zap"
)

// OpenAI
//type Indexer struct {
//	oa  *myopenai.Client
//	idx *elasticsearch.SemanticIndex
//}

// Gemini
type Indexer struct {
	gm  *mygemini.Client
	idx *elasticsearch.SemanticIndex
}

func NewIndexer(gm *mygemini.Client, idx *elasticsearch.SemanticIndex) *Indexer {
	return &Indexer{gm: gm, idx: idx}
}

func (i *Indexer) IndexOne(ctx context.Context, p *Post) error {
	text := BuildSearchText(p)

	emb, err := i.gm.EmbedText(ctx, text)
	if err != nil {
		return fmt.Errorf("embed text error: %w", err)
	}

	doc := &collection.SemanticDoc{
		PostID:    p.ID.Hex(),
		Text:      text,
		Tags:      p.Tags,
		CreatedAt: p.CreatedAt,
		Embedding: emb,
	}

	if err := i.idx.IndexDoc(ctx, doc); err != nil {
		return fmt.Errorf("index doc error: %w", err)
	}
	return nil
}

// Reindex toàn bộ collection
func (i *Indexer) ReindexAll(ctx context.Context) error {
	// check mapping dims nếu muốn: gọi EnsureIndex với len(emb) mẫu
	logger.L().Info("Start reindex all posts")
	var (
		post Post
		DB   = mongo.GetMongoDB()
	)

	count := 0
	err := post.IterAll(DB, bson.M{}, func(p *Post) error {
		if err := i.IndexOne(ctx, p); err != nil {
			// tùy bạn: có thể log và tiếp tục, hoặc dừng luôn
			logger.L().Error("index post error", zap.String("post_id", p.ID.Hex()), zap.Error(err))
			return err
		}
		count++
		if count%100 == 0 {
			logger.L().Info("Reindexed posts", zap.Int("count", count))
		}
		return nil
	})
	if err != nil {
		return err
	}

	logger.L().Info("Reindex done", zap.Int("total", count))
	return nil
}
