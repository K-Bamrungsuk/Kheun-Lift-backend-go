package entity

type WeightClass struct {
	ID        int
	Gender    string
	Name      string
	MinWeight float64
	MaxWeight *float64
}

// WeightClassCount is how many rows of an admin list fall in one class.
type WeightClassCount struct {
	WeightClass *struct { // nil for users without a class
		ID     int
		Name   string
		Gender string
	}
	Count int
}
