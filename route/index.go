package route

import (
	"github.com/Lzrb0x/task-api-gin/route/handlers"
	"github.com/gin-gonic/gin"
)

func InitRoutes() *gin.Engine {
	handler := gin.Default()

	handler.POST("/task", handlers.CreateTaskHandler)

	return handler
}
