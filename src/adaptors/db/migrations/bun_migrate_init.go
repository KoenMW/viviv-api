package migration

import (
	"context"
	"fmt"
	"go-api/src/domain/model"
	"go-api/src/ports/db"
	"go-api/src/ports/migration"
	"log"
	"time"

	"github.com/google/uuid"
)

type migrations struct {
	dbAdapter db.DB
}

func (m *migrations) Up(ctx context.Context) error {
	db, err := m.dbAdapter.GetDB(ctx)
	if err != nil {
		log.Printf("[ERROR] failed to get DB for migrations: %v", err)
		return err
	}

	if _, err := db.NewCreateTable().
		Model((*model.User)(nil)).
		IfNotExists().
		Exec(ctx); err != nil {
		log.Printf("[ERROR] failed to create users table: %v", err)
		return err
	}

	if _, err := db.NewCreateTable().
		Model((*model.Topic)(nil)).
		IfNotExists().
		Exec(ctx); err != nil {
		return err
	}

	now := time.Now().UTC()

	topics := []model.Topic{
		{ID: uuid.New(), Name: "Lichaamsfuncties", Color: "red", CreatedAt: now, UpdatedAt: now},
		{ID: uuid.New(), Name: "Mentaal welbevinden", Color: "blue", CreatedAt: now, UpdatedAt: now},
		{ID: uuid.New(), Name: "Zingeving", Color: "purple", CreatedAt: now, UpdatedAt: now},
		{ID: uuid.New(), Name: "Kwaliteit van leven", Color: "yellow", CreatedAt: now, UpdatedAt: now},
		{ID: uuid.New(), Name: "Meedoen", Color: "orange", CreatedAt: now, UpdatedAt: now},
		{ID: uuid.New(), Name: "Dagelijks functioneren", Color: "green", CreatedAt: now, UpdatedAt: now},
	}

	var errs []error

	for _, topic := range topics {
		_, err := db.NewInsert().
			Model(&topic).
			On("CONFLICT (name) DO NOTHING").
			Exec(ctx)

		if err != nil {
			log.Printf("Failed to insert topic %s: %v", topic.Name, err)
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("Encountered %d errors during topic insertion: %v", len(errs), errs)
	}

	if _, err := db.NewCreateTable().
		Model((*model.Questionnaire)(nil)).
		IfNotExists().
		Exec(ctx); err != nil {
		return err
	}

	_, err = db.NewCreateTable().
		Model((*model.Question)(nil)).
		IfNotExists().
		ForeignKey(`("topic_id") REFERENCES "topics" ("id") ON DELETE CASCADE`).
		ForeignKey(`("questionnaire_id") REFERENCES "questionnaires" ("id") ON DELETE CASCADE`).
		Exec(ctx)

	return err
}

func NewMigrations(dbAdapter db.DB) migration.Migration {
	migrations := &migrations{
		dbAdapter: dbAdapter,
	}

	dbAdapter.NotifyFirstAvailable(migrations.Up)
	return migrations
}
