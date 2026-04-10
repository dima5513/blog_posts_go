package main

import (
	"log/slog"
	"os"

	_ "github.com/dima5513/posts-blog/docs"
	"github.com/dima5513/posts-blog/internal/app/server"
	"github.com/dima5513/posts-blog/internal/shared/config"
	"github.com/dima5513/posts-blog/pkg/database"
	"github.com/labstack/echo/v5"
)

func main() {

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	slog.SetDefault(logger)

	if err := config.InitConfig(); err != nil {
		slog.Error("load envs with failed: ", "error", err)
		os.Exit(1)
	}

	if err := database.InitDB(); err != nil {
		slog.Error("failed connection to database: ", "error", err)
		os.Exit(1)
	}

	defer database.Close()

	s := server.New(echo.New(), config.EnvConfig.Server.Port)

	s.Start()

}
