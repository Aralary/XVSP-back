package usecase

import (
	"context"
	"xvsp-back/internal/entity"
)

func (uc *UseCase) DeleteUser(u entity.User, ctx context.Context) bool {
	return true
}