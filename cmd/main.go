package main

import (
	"log"

	_ "github.com/dima5513/posts-blog/docs"
	"github.com/dima5513/posts-blog/internal/app/server"
	"github.com/dima5513/posts-blog/internal/shared/config"
	"github.com/dima5513/posts-blog/pkg/database"
	"github.com/labstack/echo/v5"
)

func main() {

	if err := config.InitConfig(); err != nil {
		log.Fatal("load envs with failed: ", err)
	}

	if err := database.InitDB(); err != nil {
		log.Fatal("failed connection to database: ", err)
	}

	defer database.Close()

	s := server.New(echo.New(), config.EnvConfig.Server.Port)

	s.Start()

}
