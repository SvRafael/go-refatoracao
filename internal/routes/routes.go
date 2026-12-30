package routes

import (
	"github.com/gorilla/mux"
)

func SetupRoutes() *mux.Router {

	r := mux.NewRouter()

	SetupItemRoutes(r)
	SetupCategoriaRoutes(r)

	return r
}
