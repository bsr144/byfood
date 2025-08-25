package usecase

import (
	"context"
)

func (uc *bookUseCase) Delete(ctx context.Context, id string) error {
	return uc.bookRepo.Delete(ctx, id)
}
