package controller

import (
	"Student-Management/collection/post"
	"Student-Management/consts"
	"Student-Management/utils"
	"context"
	"github.com/gin-gonic/gin"
	"net/http"
)

func SearchHandler(s *post.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		q := c.Query("q")
		if q == "" {
			utils.Error(c, http.StatusBadRequest, "q is required")
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), consts.DB_TIME_OUT)
		defer cancel()

		results, err := s.SearchSemantic(ctx, q, 10)
		if err != nil {
			utils.Error(c, http.StatusInternalServerError, err.Error())
			return
		}

		utils.Success(c, results)
	}
}

func ReindexHandler(idx *post.Indexer) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		_ = ctx
		// Ở đây bạn có thể inject repo qua context / global. Demo đơn giản bỏ qua.
		// Thực tế: nên không cho reindex full qua HTTP hoặc yêu cầu auth.

		utils.Error(c, http.StatusNotImplemented, "Reindex handler chưa được implement")
	}
}
