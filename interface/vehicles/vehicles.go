package vehicles

import "errors"

type Vehicle interface {
	Distance() float64
}

const (
	CarVehilce        = "CAR"
	MotorcycleVehicle = "MOTORCYCLE"
	TruckVehicle      = "TRUCK"
)

func New(v string, time int64) (Vehicle, error) {
	switch v {
	case CarVehilce:
		return &Car{Time: time}, nil
	case MotorcycleVehicle:
		return &Motorcycle{Time: time}, nil
	case TruckVehicle:
		return &Truck{Time: time}, nil
	default:
		return nil, errors.New("There isn't a type of that vehicle ")
	}
}

type Car struct {
	Time int64
}

func (c *Car) Distance() float64 {
	return 100 * (float64(c.Time) / 60)
}

type Motorcycle struct {
	Time int64
}

func (m *Motorcycle) Distance() float64 {
	return 120 * (float64(m.Time) / 60)
}

type Truck struct {
	Time int64
}

func (t *Truck) Distance() float64 {
	return 70 * (float64(t.Time) / 60)
}
