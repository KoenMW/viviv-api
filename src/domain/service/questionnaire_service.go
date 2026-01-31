package service

import (
	"context"
	"go-api/src/domain/helper"
	"go-api/src/domain/model"
	"go-api/src/ports/repository"

	"go-api/src/ports/service"

	"github.com/google/uuid"
)

type QuestionnaireService struct {
	repo repository.QuestionnaireRepository
}

func (s *QuestionnaireService) List(ctx context.Context, perPage int, page int) ([]*model.ListQuestionnairesDTO, error) {
	return s.repo.List(ctx, perPage, page)
}

func (s *QuestionnaireService) Create(ctx context.Context, dto *model.CreateQuestionnaireDTO) (*model.QuestionnaireDTO, error) {
	zero := &model.QuestionnaireDTO{}
	if err := dto.Validate(); err != nil {
		return zero, err
	}

	entity := model.NewEntity[*model.Questionnaire]()
	dto.ApplyToEntity(entity)

	entity.SetID(uuid.New())
	entity.SetCreatedAt()
	entity.SetUpdatedAt()

	saved, err := s.repo.Create(ctx, entity)
	if err != nil {
		return zero, err
	}

	return helper.EntityToDTO[*model.Questionnaire, *model.QuestionnaireDTO](saved), nil
}

func (s *QuestionnaireService) GetByID(ctx context.Context, id uuid.UUID) (*model.QuestionnaireDTO, error) {
	zero := &model.QuestionnaireDTO{}
	e, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return zero, err
	}
	var dto = model.NewEntity[*model.QuestionnaireDTO]()
	dto.ReceiveEntity(e)
	return dto, nil
}

func (s *QuestionnaireService) Update(ctx context.Context, id uuid.UUID, dto *model.QuestionnaireDTO) (*model.QuestionnaireDTO, error) {
	zero := &model.QuestionnaireDTO{}
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return zero, err
	}
	if err := dto.Validate(); err != nil {
		return zero, err
	}
	entity := model.NewEntity[*model.Questionnaire]()
	dto.ApplyToEntity(entity)
	entity.SetID(id)
	entity.SetUpdatedAt()
	e, err := s.repo.Update(ctx, id, entity)
	if err != nil {
		return zero, err
	}
	return helper.EntityToDTO[*model.Questionnaire, *model.QuestionnaireDTO](e), nil
}

func (s *QuestionnaireService) Delete(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	return s.repo.Delete(ctx, id)
}

func (s *QuestionnaireService) Count(ctx context.Context) (int, error) {
	return s.repo.Count(ctx)
}

func NewQuestionnaireService(
	repo repository.QuestionnaireRepository,
) service.QuestionnaireService {
	return &QuestionnaireService{
		repo: repo,
	}
}
