package domain

import "time"

type User struct {
	ID      int       `json:"ID"`
	Name    string    `json:"Name"`
	Email   string    `json:"Email"`
	Phone   string    `json:"Phone"`
	Created time.Time `json:"Created"`
	Updated time.Time `json:"Updated"`
}
