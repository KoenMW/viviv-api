package model

import (
	"database/sql/driver"
	"fmt"

	"github.com/cridenour/go-postgis"
)

type Point struct {
	X float64
	Y float64
}

// Functions below are needed for converting between postgres point type and Go's struct
// if database supports postGIS, use it

func (p *Point) Scan(src any) error {
	if src == nil {
		*p = Point{}
		return nil
	}

	b, ok := src.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into Point", src)
	}

	var pgPoint postgis.PointS
	if err := pgPoint.Scan(b); err != nil {
		return fmt.Errorf("failed to parse PostGIS geometry: %w", err)
	}

	p.X = pgPoint.X
	p.Y = pgPoint.Y
	return nil
}

func (p Point) Value() (driver.Value, error) {
	return fmt.Sprintf("SRID=28992;POINT(%f %f)", p.X, p.Y), nil
}
