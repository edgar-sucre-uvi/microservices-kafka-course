package api

import (
	"net/http"
)

type Binder interface {
	Get(route string, handler func(*http.Request) error)
	Post(route string, handler func(*http.Request) error)
	Delete(route string, handler func(*http.Request) error)
}
