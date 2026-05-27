package account

import "time"

const StatusActive = "active"
const StatusSuspended = "suspended"

type Account struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Slug       string    `json:"slug"`
	MaxDevices int       `json:"max_devices"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateAccountRequest struct {
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	MaxDevices int    `json:"max_devices"`
}

type UpdateAccountRequest struct {
	Name       *string `json:"name"`
	MaxDevices *int    `json:"max_devices"`
	Status     *string `json:"status"`
}
