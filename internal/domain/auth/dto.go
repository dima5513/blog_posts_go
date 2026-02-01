package auth

type RegisterRequestDto struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequestDto struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
