package http

import (
	"xvsp-back/internal/usecase"
)

type Handlers struct {
	uc   *usecase.UseCase
}

type Option func(*Handlers)

func WithUseCase(uc *usecase.UseCase) Option {
	return func(c *Handlers) {
		c.uc = uc
	}
}

func New(opts ...Option) *Handlers {
	controller := &Handlers{}
	for _, opt := range opts {
		opt(controller)
	}
	return controller
}
