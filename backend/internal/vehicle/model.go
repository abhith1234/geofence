// Package vehicle implements vehicle registration and listing.
package vehicle

import (
	"errors"
	"strings"
	"time"
)

type Vehicle struct {
	ID            string    `json:"id"`
	VehicleNumber string    `json:"vehicle_number"`
	DriverName    string    `json:"driver_name"`
	VehicleType   string    `json:"vehicle_type"`
	Phone         string    `json:"phone"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// CreateRequest is the POST /vehicles body.
type CreateRequest struct {
	VehicleNumber string `json:"vehicle_number"`
	DriverName    string `json:"driver_name"`
	VehicleType   string `json:"vehicle_type"`
	Phone         string `json:"phone"`
}

// ErrDuplicate is returned when the vehicle number is already registered.
var ErrDuplicate = errors.New("a vehicle with this vehicle_number is already registered")

// Validate trims all fields and checks that each is present.
func (r *CreateRequest) Validate() error {
	r.VehicleNumber = strings.TrimSpace(r.VehicleNumber)
	r.DriverName = strings.TrimSpace(r.DriverName)
	r.VehicleType = strings.TrimSpace(r.VehicleType)
	r.Phone = strings.TrimSpace(r.Phone)

	switch {
	case r.VehicleNumber == "":
		return errors.New("vehicle_number is required")
	case r.DriverName == "":
		return errors.New("driver_name is required")
	case r.VehicleType == "":
		return errors.New("vehicle_type is required")
	case r.Phone == "":
		return errors.New("phone is required")
	}
	return nil
}
