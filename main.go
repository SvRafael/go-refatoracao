package main

import (
	"log"
	"myapi/internal/config"
	"myapi/internal/handlers"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {

	config.ConnectDatabase()

	r := mux.NewRouter()

	// Endpoints para Itens
	r.HandleFunc("/api/itens", handlers.ListItens).Methods("GET")                       // GET para listar todos os itens
	r.HandleFunc("/api/itens/{id}", handlers.GetItem).Methods("GET")                    // GET para buscar um item (espera id via query: ?id=1)
	r.HandleFunc("/api/itens/codigo/{codigo}", handlers.GetItemByCodigo).Methods("GET") // get-code?codigo=TEC001
	r.HandleFunc("/api/itens", handlers.CreateItem).Methods("POST")                     // POST para criar um item
	r.HandleFunc("/api/itens", handlers.UpdateItem).Methods("PUT")                      // PUT para atualizar um item (JSON com id)
	r.HandleFunc("/api/itens/{id}", handlers.DeleteItem).Methods("DELETE")              // DELETE para deletar um item (espera id via query: ?id=1)

	// Endpoints para Categorias
	r.HandleFunc("/api/categorias", handlers.ListCategorias).Methods("GET")          // GET para listar todas as categorias
	r.HandleFunc("/api/categorias/{id}", handlers.GetCategoria).Methods("GET")       // GET para buscar uma categoria (espera id via query)
	r.HandleFunc("/api/categorias", handlers.CreateCategoria).Methods("POST")        // POST para criar uma categoria
	r.HandleFunc("/api/categorias", handlers.UpdateCategoria).Methods("PUT")         // PUT para atualizar uma categoria (JSON com id)
	r.HandleFunc("/api/categorias/{id}", handlers.DeleteCategoria).Methods("DELETE") // DELETE para deletar uma categoria (espera id via query)

	log.Println("Servidor rodando na porta 8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
