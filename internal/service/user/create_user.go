package user

import (
	"context"
	"fmt"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
)

func (s *Service) CreateUser(ctx context.Context, user models.User) error {
	err := s.userStorage.CreateUser(ctx, user)
	if err != nil {
		return fmt.Errorf("userStorage.CreateUser(): %w", err)
	}

	return nil
}
