package repository

import (
	"context"
	"go-api/src/domain/model"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type QuestionnaireRepository interface {
	GetDB(ctx context.Context) (*bun.DB, error)
	Create(ctx context.Context, questionnaire *model.Questionnaire) (*model.Questionnaire, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.Questionnaire, error)
	Update(ctx context.Context, id uuid.UUID, questionnaire *model.Questionnaire) (*model.Questionnaire, error)
	Delete(ctx context.Context, id uuid.UUID) (uuid.UUID, error)
	Count(ctx context.Context) (int, error)
	List(ctx context.Context, perPage int, page int) ([]*model.ListQuestionnairesDTO, error)
}
