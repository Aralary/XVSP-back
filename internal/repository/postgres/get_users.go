package postgres

import (
	"xvsp-back/internal/entity"

	"github.com/google/uuid"
)

func (c *Client) GetUsers() []entity.User {
	return nil
}

func (c *Client) GetUserByEmail(email string) entity.User {
	return entity.User{}
}

func (c *Client) GetUserByToken(token uuid.UUID) entity.User {
	return entity.User{}
}
