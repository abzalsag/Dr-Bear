package domain

import (
	"errors"
	"time"
)

var (
	ErrNotFound       = errors.New("visit or doctor not found")
	ErrDoctorNotFound = errors.New("doctor not found")
	ErrSlotTaken      = errors.New("slot already booked")
	ErrInvalidSlot    = errors.New("slot outside the published schedule")
)

type Doctor struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Specialty string `json:"specialty"`
	Clinic    string `json:"clinic"`
	Initials  string `json:"initials"`
	Price     int32  `json:"price"`
	Rating    string `json:"rating"`
	Bio       string `json:"bio"`
}

type Visit struct {
	ID       int64     `json:"id"`
	DoctorID int64     `json:"doctor_id"`
	StartsAt time.Time `json:"starts_at"`
	Status   string    `json:"status"`
}

type VisitDetails struct {
	Visit
	Name      string `json:"name"`
	Specialty string `json:"specialty"`
	Clinic    string `json:"clinic"`
}
