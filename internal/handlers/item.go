package handlers

import (
	"encoding/json"
	"errors"
	"myapi/internal/config"
	"myapi/internal/models"
	"myapi/internal/repositories"
	"myapi/internal/services"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

// ==================== HANDLERS PARA ITENS ====================

// Listar todos os itens
func ListItens(w http.ResponseWriter, r *http.Request) {
	repository := repositories.NewItemRepository()
	items, err := repository.ListAll()
	if err != nil {
		http.Error(w, "erro ao listar itens", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(items)
}

// Buscar um único item pelo id (path param: /api/itens/{id})
func GetItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	idStr := vars["id"]
	if idStr == "" {
		http.Error(w, "ID não fornecido", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	repository := repositories.NewItemRepository()
	item, err := repository.GetById(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "item não encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, "erro ao buscar item", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "erro ao serializar resposta", http.StatusInternalServerError)
		return
	}
}

// Buscar um item pelo campo "codigo"
func GetItemByCodigo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	cod := vars["codigo"]
	if cod == "" {
		http.Error(w, "Código não fornecido", http.StatusBadRequest)
		return
	}
	repository := repositories.NewItemRepository()
	item, err := repository.GetByCod(cod)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "item não encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, "erro ao buscar item", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(item)
}

// Criar um novo item (envie JSON via POST)
func CreateItem(w http.ResponseWriter, r *http.Request) {
	var item models.Item

	if _, err := services.CreateItem(&item); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	repository := repositories.NewItemRepository()
	createdItem, err := repository.CreateItem(&item)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(createdItem)
}

// Atualizar um item (envie JSON via PUT, com o campo id preenchido)
func UpdateItem(w http.ResponseWriter, r *http.Request) {
	var item models.Item
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Erro ao decodificar o item", http.StatusBadRequest)
		return
	}
	if err := config.Database.Save(&item).Error; err != nil {
		http.Error(w, "Erro ao atualizar o item", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(item)
}

// Deletar um item (via query string: ?id=1)
func DeleteItem(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	if idStr == "" {
		http.Error(w, "ID não fornecido", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	if err := config.Database.Delete(&models.Item{}, id).Error; err != nil {
		http.Error(w, "Erro ao deletar o item", http.StatusInternalServerError)
		return
	}
	w.Write([]byte("Item deletado com sucesso"))
}
