package entity

import "github.com/google/uuid"

type User struct {
	Email string
	Token uuid.UUID
}