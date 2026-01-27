package db

import (
	"context"
	"errors"
	"go-api/src/domain/core"
	"go-api/src/domain/model"
	"log"

	dbPort "go-api/src/ports/db"
	repoPort "go-api/src/ports/repository"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type QuestionnaireRepository struct {
	*BaseRepository[*model.Questionnaire]
}

func NewQuestionnaireRepository(db dbPort.DB) repoPort.QuestionnaireRepository {
	return &QuestionnaireRepository{
		BaseRepository: NewBaseRepository[*model.Questionnaire](db),
	}
}

func (r *QuestionnaireRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Questionnaire, error) {
	db, err := r.db.GetDB(ctx)
	if err != nil {
		return nil, err
	}

	var entity model.Questionnaire
	err = db.NewSelect().
		Model(&entity).
		Relation("Questions").
		Where(core.WhereId, id).
		Scan(ctx)

	return &entity, err
}

func (r *QuestionnaireRepository) Create(
	ctx context.Context,
	questionnaire *model.Questionnaire,
) (*model.Questionnaire, error) {

	db, err := r.db.GetDB(ctx)
	if err != nil {
		return nil, err
	}

	err = db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {

		if _, err := tx.NewInsert().
			Model(questionnaire).
			Exec(ctx); err != nil {
			return err
		}

		for i := range questionnaire.Questions {
			questionnaire.Questions[i].QuestionnaireID = questionnaire.ID
		}

		if len(questionnaire.Questions) > 0 {
			log.Printf("Inserting %d questions", len(questionnaire.Questions))
			if _, err := tx.NewInsert().
				Model(&questionnaire.Questions).
				Exec(ctx); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		log.Printf("Error creating questionnaire: %v", err)
		return nil, err
	}

	return questionnaire, nil
}

func (r *QuestionnaireRepository) Update(
	ctx context.Context,
	id uuid.UUID,
	questionnaire *model.Questionnaire,
) (*model.Questionnaire, error) {

	db, err := r.db.GetDB(ctx)
	if err != nil {
		return nil, err
	}

	err = db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		res, err := tx.NewUpdate().
			Model(questionnaire).
			Where("id = ?", questionnaire.ID).
			Exec(ctx)
		if err != nil {
			return err
		}

		rows, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if rows == 0 {
			return errors.New("questionnaire not found")
		}

		if _, err := tx.NewDelete().
			Model((*model.Question)(nil)).
			Where("questionnaire_id = ?", questionnaire.ID).
			Exec(ctx); err != nil {
			return err
		}

		for i := range questionnaire.Questions {
			questionnaire.Questions[i].ID = uuid.New()
			questionnaire.Questions[i].QuestionnaireID = questionnaire.ID
		}

		log.Printf("Inserting %d questions", len(questionnaire.Questions))
		if len(questionnaire.Questions) > 0 {
			if _, err := tx.NewInsert().
				Model(&questionnaire.Questions).
				Exec(ctx); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		log.Printf("Error updating questionnaire: %v", err)
		return nil, err
	}

	return questionnaire, nil
}
