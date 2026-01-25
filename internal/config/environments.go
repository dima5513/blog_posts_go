package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type ServerEnvironments struct {
	Port string
}

type JwtEnvironments struct {
	AccessTokenExpiresHours  int
	RefreshTokenExpiresHours int
	AccessTokenSecretKey     string
	RefreshTokenSecretKey    string
}

type DatabaseEnvironments struct {
	PostgresHost     string
	PostgresPort     string
	PostgresUser     string
	PostgresPassword string
	PostgresDatabase string
}

type EnvironmentsConfig struct {
	Database DatabaseEnvironments
	Server   ServerEnvironments
	Jwt      JwtEnvironments
}

var EnvConfig *EnvironmentsConfig

func InitConfig() error {

	_ = godotenv.Load()

	jwtAccessTokenExpiresHours, err := strconv.Atoi(getEnv("JWT_ACCESS_TOKEN_EXPIRES_HOURS"))

	if err != nil {
		return err
	}

	jwtRefreshTokenExpiresDays, err := strconv.Atoi(getEnv("JWT_REFRESH_TOKEN_EXPIRES_DAYS"))

	if err != nil {
		return err
	}

	EnvConfig = &EnvironmentsConfig{
		Database: DatabaseEnvironments{
			PostgresHost:     getEnv("POSTGRES_HOST"),
			PostgresPort:     getEnv("POSTGRES_PORT"),
			PostgresUser:     getEnv("POSTGRES_USER"),
			PostgresPassword: getEnv("POSTGRES_PASSWORD"),
			PostgresDatabase: getEnv("POSTGRES_DB"),
		},
		Server: ServerEnvironments{Port: getEnv("BACKEND_API_PORT")},
		Jwt: JwtEnvironments{
			AccessTokenExpiresHours:  jwtAccessTokenExpiresHours,
			RefreshTokenExpiresHours: jwtRefreshTokenExpiresDays,
			AccessTokenSecretKey:     getEnv("JWT_ACCESS_TOKEN_SECRET_KEY"),
			RefreshTokenSecretKey:    getEnv("JWT_REFRESH_TOKEN_SECRET_KEY"),
		},
	}

	return nil
}

func getEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("required environment variable %s is not set", key)
	}
	return value
}
