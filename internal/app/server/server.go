package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dima5513/posts-blog/internal/domain/auth"
	"github.com/dima5513/posts-blog/internal/domain/post"
	"github.com/dima5513/posts-blog/internal/domain/user"
	"github.com/dima5513/posts-blog/internal/shared/config"
	"github.com/dima5513/posts-blog/internal/shared/swagger"
	"github.com/dima5513/posts-blog/internal/shared/validators"
	"github.com/dima5513/posts-blog/pkg/jwt"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type Server struct {
	echo *echo.Echo
	port string
}

func New(e *echo.Echo, port string) *Server {

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	e.Validator = validators.NewDtoValidator()

	swagger.Register(e)

	return &Server{echo: e, port: port}
}

func (s *Server) Start() {

	s.initializeRoutes()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	addr := fmt.Sprintf(":%s", s.port)

	sc := &echo.StartConfig{HideBanner: true, Address: addr, GracefulTimeout: 5 * time.Second}

	go func() {
		if err := sc.Start(ctx, s.echo); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Printf("Server failed to start: %v\n", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()

	fmt.Println("Server shutting down...")

}

func (s *Server) initializeRoutes() {
	group := s.echo.Group("/api")

	jwtService := jwt.NewJwtService(
		config.EnvConfig.Jwt.AccessTokenSecretKey,
		config.EnvConfig.Jwt.RefreshTokenSecretKey,
		config.EnvConfig.Jwt.AccessTokenExpiresHours,
		config.EnvConfig.Jwt.RefreshTokenExpiresDays)

	auth.AddRoutes(group.Group("/auth"), jwtService)
	user.AddRoutes(group.Group("/users"), jwtService)
	post.AddRoutes(group.Group("/posts"), jwtService)
}
