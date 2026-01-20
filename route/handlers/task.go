package handlers

import (
	"github.com/Lzrb0x/task-api-gin/db"
	"github.com/gin-gonic/gin"
)

func CreateTaskHandler(c *gin.Context) {
	var payload db.CreateTaskPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	_, err := db.TaskRepository.CreateTask(payload)
	if err != nil {
		c.JSON(500, gin.H{"error": true, "message": "Failed to create task"})
		return
	}

	c.JSON(201, gin.H{"error": false, "title": &payload.Title})
}
