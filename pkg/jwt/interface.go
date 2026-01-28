package jwt

type JwtService interface {
	GenerateAccessToken(userId, username, email string) (string, error)
	GenerateRefreshToken(userId, username, email string) (string, error)
	VerifyAccessToken(tokenString string) (*JwtClaims, error)
	VerifyRefreshToken(tokenString string) (*JwtClaims, error)
}
