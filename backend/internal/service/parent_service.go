package service

import (
	"supplier-management/internal/model"
	"supplier-management/internal/repository"
)

type ParentService interface {
	GetGroups() ([]model.Group, error)
	GetMaterials() ([]model.Material, error)
}

type parentService struct {
	repo repository.ParentRepository
}

func NewParentService(repo repository.ParentRepository) ParentService {
	return &parentService{
		repo: repo,
	}
}

func (s *parentService) GetGroups() ([]model.Group, error) {
	return s.repo.GetGroups()
}

func (s *parentService) GetMaterials() ([]model.Material, error) {
	return s.repo.GetMaterials()
}
