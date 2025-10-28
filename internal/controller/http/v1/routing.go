package http

import (
	"net/http"
	"xvsp-back/internal/usecase"

	"github.com/labstack/echo"
)

func Router(uc *usecase.UseCase) http.Handler {
	e := echo.New()
	// тут будет происходить роутинг

	return e.Server.Handler
}