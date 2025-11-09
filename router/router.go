package router

import (
	"Student-Management/collection/post"
	"Student-Management/controller"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, searchSvc *post.Service, indexer *post.Indexer) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.GET("/search", controller.SearchHandler(searchSvc))

	// optional: reindex bằng tay
	r.POST("/reindex", controller.ReindexHandler(indexer))
}
