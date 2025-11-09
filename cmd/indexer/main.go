package main

import (
	"Student-Management/collection/post"
	"Student-Management/config"
	"Student-Management/database/elasticsearch"
	"Student-Management/database/mongo"
	"Student-Management/lib/gemini"
	"Student-Management/logger"
	"context"
	"go.uber.org/zap"
	"log"
)

// worker reindex từ Mongo → OpenAI → ES
func main() {
	cfg, err := config.Load()
	_ = cfg
	if err != nil {
		log.Fatalf("load config error: %v", err)
	}

	logger.Init(cfg.Env)
	logg := logger.L()

	db, err := mongo.InitMongo(cfg)
	if err != nil {
		logg.Fatal("init mongo error", zap.Error(err))
	}

	_ = db

	esClient, err := elasticsearch.InitES(cfg)
	if err != nil {
		logg.Fatal("init es error", zap.Error(err))
	}

	//oaClient := openai.InitOpenAI(cfg)
	gmiClient := gemini.InitGemini(cfg)

	semanticIndex := elasticsearch.NewSemanticIndex(esClient, cfg.SemanticIndexName)
	_ = semanticIndex.EnsureIndex(1536)
	indexer := post.NewIndexer(gmiClient, semanticIndex)

	ctx := context.Background()
	if err := indexer.ReindexAll(ctx); err != nil {
		logg.Fatal("reindex all error", zap.Error(err))
	}

	logg.Info("Reindex done")
}
