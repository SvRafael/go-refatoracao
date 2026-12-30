package repositories

import (
	"myapi/internal/config"
	"myapi/internal/models"
)

type ItemRepository struct {
}

func NewItemRepository() *ItemRepository {
	return &ItemRepository{}
}

func (r *ItemRepository) ListAll() ([]models.Item, error) {
	var items []models.Item
	if err := config.Database.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *ItemRepository) GetById(id int) (models.Item, error) {
	var item models.Item
	if err := config.Database.First(&item, id).Error; err != nil {
		return models.Item{}, err
	}
	return item, nil
}

func (r *ItemRepository) GetByCod(cod string) (models.Item, error) {
	var item models.Item
	if err := config.Database.Where("codigo = ?", cod).First(&item).Error; err != nil {
		return models.Item{}, err
	}
	return item, nil
}

func (r *ItemRepository) CreateItem(createdItem *models.Item) (models.Item, error) {
	if err := config.Database.Create(createdItem).Error; err != nil {
		return models.Item{}, err
	}
	return *createdItem, nil
}
