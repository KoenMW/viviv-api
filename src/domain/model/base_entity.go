package model

import (
	"reflect"

	"github.com/google/uuid"
)

type BaseEntity interface {
	SetID(id uuid.UUID)
	SetCreatedAt()
	SetUpdatedAt()
}

func NewEntity[T any]() T {
	var zero T
	return reflect.New(reflect.TypeOf(zero).Elem()).Interface().(T)
}

type BaseDTO[E BaseEntity] interface {
	GetID() uuid.UUID
	ApplyToEntity(entity E)
	ReceiveEntity(entity E)
	Validate() error
}

type BaseCreateDTO[E BaseEntity] interface {
	Validate() error
	ApplyToEntity(entity E)
}
