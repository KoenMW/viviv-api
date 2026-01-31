package db

import (
	"context"
	"errors"
	"fmt"
	"go-api/src/domain/core"
	"go-api/src/domain/model"
	"log"

	dbPort "go-api/src/ports/db"
	"go-api/src/ports/repository"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type QuestionnaireRepository struct {
	repository.BaseRepository[*model.Questionnaire]
}

func NewQuestionnaireRepository(db dbPort.DB) repository.QuestionnaireRepository {
	return &QuestionnaireRepository{
		BaseRepository: NewBaseRepository[*model.Questionnaire](db),
	}
}

func (r *QuestionnaireRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Questionnaire, error) {
	db, err := r.GetDB(ctx)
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

func (r *QuestionnaireRepository) List(ctx context.Context, perPage int, page int) ([]*model.ListQuestionnairesDTO, error) {
	db, err := r.GetDB(ctx)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		SELECT 
			q.id,
			q.title,
			COUNT(ques.id) AS questions,
			q.color
		FROM questionnaires as q
		LEFT JOIN questions as ques ON q.id = ques.questionnaire_id
		GROUP BY q.id
		ORDER BY q.created_at DESC
		LIMIT %d OFFSET %d
	`, perPage, (page-1)*perPage)

	var entities []*model.ListQuestionnairesDTO
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var dto model.ListQuestionnairesDTO
		if err := rows.Scan(
			&dto.ID,
			&dto.Title,
			&dto.Questions,
			&dto.Color,
		); err != nil {
			return nil, err
		}
		entities = append(entities, &dto)
	}

	return entities, err
}

func (r *QuestionnaireRepository) Create(
	ctx context.Context,
	questionnaire *model.Questionnaire,
) (*model.Questionnaire, error) {

	db, err := r.GetDB(ctx)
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
			if _, err := tx.NewInsert().
				Model(&questionnaire.Questions).
				Exec(ctx); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		log.Printf("[ERROR] Error creating questionnaire: %v", err)
		return nil, err
	}

	return questionnaire, nil
}

func (r *QuestionnaireRepository) Update(
	ctx context.Context,
	id uuid.UUID,
	questionnaire *model.Questionnaire,
) (*model.Questionnaire, error) {

	db, err := r.GetDB(ctx)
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
		log.Printf("[ERROR] Error updating questionnaire: %v", err)
		return nil, err
	}

	return questionnaire, nil
}
