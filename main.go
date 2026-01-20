package main

import (
	"context"
	"net/http"

	"github.com/Lzrb0x/task-api-gin/config"
	"github.com/Lzrb0x/task-api-gin/db"
	"github.com/Lzrb0x/task-api-gin/route"
)

func main() {
	db.InitDB()

	handler := route.InitRoutes()

	server := &http.Server{
		Addr:    config.Config.Port,
		Handler: handler,
	}
	defer db.DB.Close(context.Background())

	server.ListenAndServe()
}
