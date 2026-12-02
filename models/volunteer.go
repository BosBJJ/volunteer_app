package models

import "time"

type Volunteer struct {
	Id           int       `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	RegisteredAt time.Time `json:"registeredAt"`
	UserID       *int      `json:"user_id"`
}

type VolunteerUpdate struct {
	Name  *string `json:"name"`
	Email *string `json:"email"`
}
