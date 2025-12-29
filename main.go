package main

import (
	"fmt"
	"wordsapp/service"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化服务
	wordService, err := service.NewJSONWordService("data.json")
	if err != nil {
		panic(err)
	}

	// 初始化Gin路由
	r := gin.Default()

	// 获取待背单词接口
	r.GET("/pending_review_words", func(c *gin.Context) {
		// 直接从查询参数获取user_id
		userIDStr := c.Query("user_id")
		if userIDStr == "" {
			c.JSON(400, gin.H{"error": "user_id is required"})
			return
		}

		// 转换为uint类型
		var userID uint
		if _, err := fmt.Sscanf(userIDStr, "%d", &userID); err != nil {
			c.JSON(400, gin.H{"error": "invalid user_id format"})
			return
		}

		// 创建请求对象
		req := service.GetPendingReviewWordsRequest{UserID: userID}

		resp, err := wordService.GetPendingReviewWords(c, req)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, resp)
	})

	// 启动服务器
	r.Run(":8080")
}