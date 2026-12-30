package routes

import (
	"myapi/internal/handlers"

	"github.com/gorilla/mux"
)

func SetupItemRoutes(r *mux.Router) {
	// Endpoints para Itens
	r.HandleFunc("/api/itens", handlers.ListItens).Methods("GET")                       // GET para listar todos os itens
	r.HandleFunc("/api/itens/{id}", handlers.GetItem).Methods("GET")                    // GET para buscar um item (espera id via query: ?id=1)
	r.HandleFunc("/api/itens/codigo/{codigo}", handlers.GetItemByCodigo).Methods("GET") // get-code?codigo=TEC001
	r.HandleFunc("/api/itens", handlers.CreateItem).Methods("POST")                     // POST para criar um item
	r.HandleFunc("/api/itens", handlers.UpdateItem).Methods("PUT")                      // PUT para atualizar um item (JSON com id)
	r.HandleFunc("/api/itens/{id}", handlers.DeleteItem).Methods("DELETE")              // DELETE para deletar um item (espera id via query: ?id=1)
}
