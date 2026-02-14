package user

import (
	"context"

	"github.com/google/uuid"
)

type userService struct {
	userRepository UserRepository
}

func NewUserService(userRepository UserRepository) UserService {
	return &userService{userRepository: userRepository}
}

func (s *userService) GetById(ctx context.Context, userId string) (*User, error) {

	id, _ := uuid.Parse(userId)

	return s.userRepository.GetById(ctx, id)
}
