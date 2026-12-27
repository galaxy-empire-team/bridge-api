package user

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"

	"github.com/google/uuid"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
)

const (
	deletedLoginPrefix      = "deleted"
	deletedLoginDigitsCount = 100000
	deleteUserAttemptsCount = 10
)

func (s *Service) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	for range deleteUserAttemptsCount {
		deletedLogin := fmt.Sprintf("%s%05d", deletedLoginPrefix, rand.IntN(deletedLoginDigitsCount))

		err := s.userStorage.DeleteUser(ctx, userID, deletedLogin)
		if err != nil {
			if errors.Is(err, models.ErrUserAlreadyExists) {
				continue
			}

			return fmt.Errorf("userStorage.DeleteUser(): %w", err)
		}

		return nil
	}

	return models.ErrUserAlreadyExists
}
