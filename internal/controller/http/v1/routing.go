package http

import (
	"net/http"

	"github.com/labstack/echo"
)

func Routes() http.Handler {
	e := echo.New()
	// тут будет происходить роутинг

	return e.Server.Handler
}