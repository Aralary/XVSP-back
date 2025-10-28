package postgres

import "github.com/google/uuid"

func (c *Client) DeleteUserByEmail(email string) error {
	return nil
}

func (c *Client) DeleteUserByToken(token uuid.UUID) error {
	return nil
}
