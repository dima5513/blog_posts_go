package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type jwtService struct {
	accessTokenSecretKey    string
	refreshTokenSecretKey   string
	accessTokenExpiresHours int
	refreshTokenExpiresDays int
}

func NewJwtService(accessTokenSecretKey, refreshTokenSecretKey string, accessTokenExpiresHours, refreshTokenExpiresDays int) JwtService {
	return &jwtService{
		accessTokenSecretKey:    accessTokenSecretKey,
		refreshTokenSecretKey:   refreshTokenSecretKey,
		accessTokenExpiresHours: accessTokenExpiresHours,
		refreshTokenExpiresDays: refreshTokenExpiresDays,
	}
}

type JwtClaims struct {
	UserId    string `json:"userId"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	TokenType string `json:"tokenType"`
	jwt.RegisteredClaims
}

func (js *jwtService) generateToken(userId, username, email, tokenType string, secretKey string, expiration time.Duration) (string, error) {
	claims := JwtClaims{
		UserId:    userId,
		Username:  username,
		Email:     email,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiration)),
			Issuer:    "blog-api",
			Audience:  jwt.ClaimStrings{"blog-client"},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secretKey))
}

func (js *jwtService) parseToken(tokenString, secretKey string) (*jwt.Token, error) {
	return jwt.ParseWithClaims(tokenString, &JwtClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secretKey), nil
	}, jwt.WithIssuer("blog-api"), jwt.WithAudience("blog-client"))
}

func (js *jwtService) GenerateAccessToken(userId, username, email string) (string, error) {
	return js.generateToken(userId, username, email, "access", js.accessTokenSecretKey, time.Hour*time.Duration(js.accessTokenExpiresHours))
}

func (js *jwtService) GenerateRefreshToken(userId, username, email string) (string, error) {
	return js.generateToken(userId, username, email, "refresh", js.refreshTokenSecretKey, time.Hour*24*time.Duration(js.refreshTokenExpiresDays))
}

func (js *jwtService) VerifyAccessToken(tokenString string) (*JwtClaims, error) {
	token, err := js.parseToken(tokenString, js.accessTokenSecretKey)
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*JwtClaims); ok {
		return claims, nil
	}
	return nil, fmt.Errorf("cannot verify jwt")
}

func (js *jwtService) VerifyRefreshToken(tokenString string) (*JwtClaims, error) {
	token, err := js.parseToken(tokenString, js.refreshTokenSecretKey)
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*JwtClaims); ok {
		return claims, nil
	}
	return nil, fmt.Errorf("cannot verify jwt")
}
