package db

import (
	"context"
	"errors"
	"go-api/src/domain/core"
	"go-api/src/domain/model"

	dbPort "go-api/src/ports/db"
	"go-api/src/ports/repository"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type BaseRepository[T model.BaseEntity] struct {
	db   dbPort.DB
	zero T
}

func NewBaseRepository[T model.BaseEntity](db dbPort.DB) repository.BaseRepository[T] {
	repo := &BaseRepository[T]{db: db, zero: model.NewEntity[T]()}

	return repo
}

func (r *BaseRepository[T]) GetDB(ctx context.Context) (*bun.DB, error) {
	return r.db.GetDB(ctx)
}

func (r *BaseRepository[T]) Create(ctx context.Context, entity T) (T, error) {
	db, err := r.db.GetDB(ctx)
	if err != nil {
		return r.zero, err
	}

	_, err = db.NewInsert().Model(entity).Exec(ctx)
	return entity, err
}

func (r *BaseRepository[T]) GetByID(ctx context.Context, id uuid.UUID) (T, error) {
	db, err := r.db.GetDB(ctx)
	if err != nil {
		return r.zero, err
	}

	entity := model.NewEntity[T]()
	err = db.NewSelect().
		Model(entity).
		Where(core.WhereId, id).
		Scan(ctx)

	if err != nil {
		return entity, err
	}

	return entity, nil
}

func (r *BaseRepository[T]) Update(ctx context.Context, id uuid.UUID, entity T) (T, error) {
	db, err := r.db.GetDB(ctx)
	if err != nil {
		return entity, err
	}

	res, err := db.NewUpdate().Model(entity).Where(core.WhereId, id).Exec(ctx)
	if err != nil {
		return entity, err
	}

	affected, _ := res.RowsAffected()
	if affected == 0 {
		return entity, errors.New(core.NoRowsAffected)
	}

	return entity, err
}

func (r *BaseRepository[T]) Delete(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	db, err := r.db.GetDB(ctx)
	if err != nil {
		return uuid.Nil, err
	}

	res, err := db.NewDelete().
		Model(r.zero).
		Where(core.WhereId, id).
		Exec(ctx)
	if err != nil {
		return id, err
	}

	affected, _ := res.RowsAffected()
	if affected == 0 {
		return id, errors.New("no rows deleted")
	}

	return id, nil
}

func (r *BaseRepository[T]) List(ctx context.Context, perPage, page int) ([]T, error) {
	db, err := r.db.GetDB(ctx)
	if err != nil {
		return nil, err
	}

	var entities []T

	err = db.NewSelect().
		Model(&entities).
		Limit(perPage).
		Offset((page - 1) * perPage).
		Scan(ctx)

	if err != nil {
		return nil, err
	}

	return entities, nil
}

func (r *BaseRepository[T]) Count(ctx context.Context) (int, error) {
	db, err := r.db.GetDB(ctx)
	if err != nil {
		return 0, err
	}

	var count int
	err = db.NewSelect().Model(r.zero).ColumnExpr("count(*)").Scan(ctx, &count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
