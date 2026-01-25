package main

import (
	"log"

	"github.com/dima5513/posts-blog/internal/config"
	"github.com/dima5513/posts-blog/pkg/database"
)

func main() {

	if err := config.InitConfig(); err != nil {
		log.Fatal("load envs with failed: ", err)
	}

	if err := database.InitDB(); err != nil {
		log.Fatal("failed connection to database: ", err)
	}

}
