package entity

import "time"

type WeightClass struct {
	ID        int
	Gender    string
	Name      string
	MinWeight float64
	MaxWeight *float64
	CreatedAt time.Time
	UpdatedAt time.Time
}
