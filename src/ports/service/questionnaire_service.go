package service

import (
	"context"
	"go-api/src/domain/model"

	"github.com/google/uuid"
)

type QuestionnaireService interface {
	Create(ctx context.Context, dto *model.CreateQuestionnaireDTO) (*model.QuestionnaireDTO, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.QuestionnaireDTO, error)
	Update(ctx context.Context, id uuid.UUID, dto *model.QuestionnaireDTO) (*model.QuestionnaireDTO, error)
	Delete(ctx context.Context, id uuid.UUID) (uuid.UUID, error)
	List(ctx context.Context, perPage int, page int) ([]*model.ListQuestionnairesDTO, error)
	Count(ctx context.Context) (int, error)
}
