package main

import "time"

type userParameters struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userRespBody struct {
	ID          string    `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Email       string    `json:"email"`
	IsChirpyRed bool      `json:"is_chirpy_red"`
}
