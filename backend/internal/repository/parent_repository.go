package repository

import (
	"supplier-management/internal/database"
	"supplier-management/internal/model"
)

type ParentRepository interface {
	GetGroups() ([]model.Group, error)
	GetMaterials() ([]model.Material, error)
}

type parentRepository struct{}

func NewParentRepository() ParentRepository {
	return &parentRepository{}
}

func (r *parentRepository) GetGroups() ([]model.Group, error) {

	var groups []model.Group

	err := database.DB.
		Order("id ASC").
		Find(&groups).Error

	return groups, err
}

func (r *parentRepository) GetMaterials() ([]model.Material, error) {

	var materials []model.Material

	err := database.DB.
		Order("material_name ASC").
		Find(&materials).Error

	return materials, err
}
