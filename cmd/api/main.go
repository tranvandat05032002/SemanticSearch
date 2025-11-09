package main

import (
	"Student-Management/collection"
	"Student-Management/collection/post"
	"Student-Management/config"
	"Student-Management/database/elasticsearch"
	"Student-Management/database/mongo"
	"Student-Management/lib/gemini"
	"Student-Management/logger"
	"Student-Management/router"
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx := context.Background()
	// 1. Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config error: %v", err)
	}

	// 2. Init logger
	logger.Init(cfg.Env)
	logg := logger.L()

	// 3. Init Mongo
	db, err := mongo.InitMongo(cfg)
	if err != nil {
		logg.Fatal("init mongo error", zapError(err))
	}

	// 4. Init Elasticsearch
	esClient, err := elasticsearch.InitES(cfg)
	if err != nil {
		logg.Fatal("init es error", zapError(err))
	}

	//// 5. Init OpenAI
	//oaClient := openai.InitOpenAI(cfg)

	// 5. Init Gemini
	gmiClient := gemini.InitGemini(cfg)

	// 6. Init repositories & services
	// EnsureIndex OpenAI
	//semanticIndex := elasticsearch.NewSemanticIndex(esClient, cfg.SemanticIndexName)
	// EnsureIndex OpenAI
	//_ = semanticIndex.EnsureIndex(1536)

	// EnsureIndex Gemini
	semanticIndex := elasticsearch.NewSemanticIndex(esClient, cfg.SemanticIndexName)
	_ = semanticIndex.EnsureIndex(3072)

	// 2. Seed một vài bài viết mẫu
	posts := post.Posts{
		{
			Title:     "Học Golang cơ bản",
			Content:   "Bài viết hướng dẫn học Golang từ cơ bản đến nâng cao, bao gồm các khái niệm như goroutine, channel, interface và struct.",
			Tags:      []string{"golang", "backend"},
			CreatedAt: time.Now(),
		},
		{
			Title:     "Phát triển REST API với Gin Gonic",
			Content:   "Cách xây dựng REST API trong Golang sử dụng framework Gin Gonic, bao gồm routing, middleware, và validation.",
			Tags:      []string{"golang", "gin", "api"},
			CreatedAt: time.Now(),
		},
		{
			Title:     "Tìm hiểu về Elasticsearch",
			Content:   "Elasticsearch là công cụ tìm kiếm và phân tích dữ liệu mạnh mẽ. Bài viết này giới thiệu khái niệm index, document, và query DSL.",
			Tags:      []string{"elasticsearch", "search", "database"},
			CreatedAt: time.Now(),
		},
		{
			Title:     "Tối ưu truy vấn MongoDB",
			Content:   "Hướng dẫn tối ưu hóa hiệu suất truy vấn MongoDB, sử dụng index và aggregate pipeline.",
			Tags:      []string{"mongodb", "performance"},
			CreatedAt: time.Now(),
		},
	}

	for _, p := range posts {
		// Lưu vào MongoDB
		if err := p.Create(db); err != nil {
			fmt.Println("❌ Lỗi lưu Mongo:", err)
			continue
		}
		fmt.Println("✅ Đã thêm post:", p.Title)

		// Gọi OpenAI tạo embedding
		text := p.Title + "\n" + p.Content

		vec, err := gmiClient.EmbedText(ctx, text)
		if err != nil {
			fmt.Println("❌ Lỗi embedding:", err)
			continue
		}

		// Index vào Elasticsearch
		doc := collection.SemanticDoc{
			PostID:    p.ID.Hex(),
			Text:      text,
			Tags:      p.Tags,
			CreatedAt: p.CreatedAt,
			Embedding: vec,
		}
		if err := semanticIndex.IndexDoc(ctx, &doc); err != nil {
			fmt.Println("❌ Lỗi index ES:", err)
		} else {
			fmt.Println("📦 Đã index ES:", p.Title)
		}
	}

	postIndexer := post.NewIndexer(gmiClient, semanticIndex)
	searchSvc := post.NewService(gmiClient, semanticIndex)

	// 7. Init HTTP server (Gin)
	r := gin.Default()
	router.RegisterRoutes(r, searchSvc, postIndexer)

	srv := &http.Server{
		Addr:    ":" + cfg.HTTPPort,
		Handler: r,
	}

	// 8. Run server + graceful shutdown
	go func() {
		logg.Info("HTTP server started", zapString("port", cfg.HTTPPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logg.Fatal("listen error", zapError(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logg.Info("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logg.Error("Server forced to shutdown", zapError(err))
	}
}

// trick nhỏ để không import zap thẳng ở trên
func zapError(err error) zap.Field {
	return zap.Error(err)
}
func zapString(k, v string) zap.Field {
	return zap.String(k, v)
}
