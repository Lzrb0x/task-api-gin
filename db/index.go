package db

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Lzrb0x/task-api-gin/config"
	"github.com/jackc/pgx/v5"
)

var DB *pgx.Conn

func InitDB() {

	var err error
	DB, err = pgx.Connect(context.Background(), config.Config.DbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}

	err = DB.Ping(context.Background())
	if err != nil {
		log.Fatal("Error connecting to the database: ", err)
		os.Exit(1)
	}

	log.Println("Connected with DB")
}
