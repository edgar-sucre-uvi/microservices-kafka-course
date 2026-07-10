package http

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	e *echo.Echo
}

func New() Handler {
	return Handler{
		e: echo.New(),
	}
}

func (h Handler) Get(route string, handler func(*http.Request) error) {
	h.e.GET(route, func(c echo.Context) error {
		return handler(c.Request())
	})
}
