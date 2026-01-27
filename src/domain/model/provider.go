package model

import (
	"errors"
	"time"

	"go-api/src/domain/core"

	"github.com/google/uuid"
)

type Provider struct {
	_           struct{}  `bun:"table:providers"`
	ID          uuid.UUID `bun:"id,pk,type:uuid"`
	Name        string    `bun:"name,notnull"`
	City        string    `bun:"city,notnull"`
	Postcode    string    `bun:"postcode,notnull"`
	Street      string    `bun:"street,notnull"`
	HouseNumber string    `bun:"house_number,notnull"`
	Topic       string    `bun:"topic,notnull"`
	Coords      Point     `bun:"coords,type:geometry(Point, 28992)"`
	CreatedAt   time.Time `bun:"created_at,notnull,default:current_timestamp"`
	UpdatedAt   time.Time `bun:"updated_at,notnull,default:current_timestamp"`
}

func (p *Provider) SetID(id uuid.UUID) {
	p.ID = id
}

func (p *Provider) GetID() uuid.UUID {
	return p.ID
}

func (p *Provider) SetCreatedAt() {
	p.CreatedAt = time.Now().UTC()
}

func (p *Provider) SetUpdatedAt() {
	p.UpdatedAt = time.Now().UTC()
}

type ProviderDTO struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	City        string    `json:"city"`
	Postcode    string    `json:"postcode"`
	Street      string    `json:"street"`
	HouseNumber string    `json:"houseNumber"`
	Topic       string    `json:"topic"`
	Coords      Point     `json:"coords"`
}

func (p *ProviderDTO) GetID() uuid.UUID {
	return p.ID
}

func (p *ProviderDTO) ApplyToEntity(prov *Provider) {
	prov.Name = p.Name
	prov.City = p.City
	prov.Postcode = p.Postcode
	prov.Street = p.Street
	prov.HouseNumber = p.HouseNumber
	prov.Topic = p.Topic
	prov.Coords = p.Coords
}

func (p *ProviderDTO) ReceiveEntity(ent *Provider) {
	p.ID = ent.ID
	p.Name = ent.Name
	p.City = ent.City
	p.Postcode = ent.Postcode
	p.Street = ent.Street
	p.HouseNumber = ent.HouseNumber
	p.Topic = ent.Topic
	p.Coords = ent.Coords
}

func (p *ProviderDTO) Validate() error {
	if p.Name == "" {
		return errors.New(core.EmptyName)
	}
	if p.City == "" {
		return errors.New(core.EmptyCity)
	}
	if p.Postcode == "" {
		return errors.New(core.EmptyPostcode)
	}
	if p.Street == "" {
		return errors.New(core.EmptyStreet)
	}
	if p.HouseNumber == "" {
		return errors.New(core.EmptyHouseNumber)
	}
	if p.Topic == "" {
		return errors.New(core.EmptyTopic)
	}
	if p.Coords.X == 0.0 {
		return errors.New(core.EmptyCoordsX)
	}
	if p.Coords.Y == 0.0 {
		return errors.New(core.EmptyCoordsY)
	}

	return nil
}

type CreateProviderDTO struct {
	Name        string `json:"name"`
	City        string `json:"city"`
	Postcode    string `json:"postcode"`
	Street      string `json:"street"`
	HouseNumber string `json:"houseNumber"`
	Topic       string `json:"topic"`
	Coords      Point  `json:"coords"`
}

func (p *CreateProviderDTO) ApplyToEntity(prov *Provider) {
	prov.Name = p.Name
	prov.City = p.City
	prov.Postcode = p.Postcode
	prov.Street = p.Street
	prov.HouseNumber = p.HouseNumber
	prov.Topic = p.Topic
	prov.Coords = p.Coords
}

func (p *CreateProviderDTO) Validate() error {
	if p.Name == "" {
		return errors.New(core.EmptyName)
	}
	if p.City == "" {
		return errors.New(core.EmptyCity)
	}
	if p.Postcode == "" {
		return errors.New(core.EmptyPostcode)
	}
	if p.Street == "" {
		return errors.New(core.EmptyStreet)
	}
	if p.HouseNumber == "" {
		return errors.New(core.EmptyHouseNumber)
	}
	if p.Topic == "" {
		return errors.New(core.EmptyTopic)
	}
	if p.Coords.X == 0.0 {
		return errors.New(core.EmptyCoordsX)
	}
	if p.Coords.Y == 0.0 {
		return errors.New(core.EmptyCoordsY)
	}
	return nil
}
