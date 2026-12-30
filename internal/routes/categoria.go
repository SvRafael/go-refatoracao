package routes

import (
	"myapi/internal/handlers"

	"github.com/gorilla/mux"
)

func SetupCategoriaRoutes(r *mux.Router) {
	// Endpoints para Categorias
	r.HandleFunc("/api/categorias", handlers.ListCategorias).Methods("GET")          // GET para listar todas as categorias
	r.HandleFunc("/api/categorias/{id}", handlers.GetCategoria).Methods("GET")       // GET para buscar uma categoria (espera id via query)
	r.HandleFunc("/api/categorias", handlers.CreateCategoria).Methods("POST")        // POST para criar uma categoria
	r.HandleFunc("/api/categorias", handlers.UpdateCategoria).Methods("PUT")         // PUT para atualizar uma categoria (JSON com id)
	r.HandleFunc("/api/categorias/{id}", handlers.DeleteCategoria).Methods("DELETE") // DELETE para deletar uma categoria (espera id via query)
}
