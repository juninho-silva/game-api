package models

import "time"

type Game struct {
	ID          string    `json:"id"`
	Title       string    `json:"title" binding:"required"`
	Genre       string    `json:"genre" binding:"required"`
	ReleaseYear int       `json:"release_year" binding:"required,min=1970,max=2100"`
	Platform    string    `json:"platform"`
	Publisher   string    `json:"publisher"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type GameCreateDTO struct {
	Title       string `json:"title" binding:"required"`
	Genre       string `json:"genre" binding:"required"`
	ReleaseYear int    `json:"release_year" binding:"required,min=1970,max=2100"`
	Platform    string `json:"platform"`
	Publisher   string `json:"publisher"`
}

type GameUpdateDTO struct {
	Title       string `json:"title"`
	Genre       string `json:"genre"`
	ReleaseYear int    `json:"release_year" binding:"omitempty,min=1970,max=2100"`
	Platform    string `json:"platform"`
	Publisher   string `json:"publisher"`
}
