package service

import (
	"supplier-management/internal/model"
	"supplier-management/internal/repository"
)

type SupplierService interface {
	GetAll(search string, status string, page int, limit int) ([]model.Supplier, int64, error)
	GetByID(id uint) (*model.Supplier, error)
	Create(supplier *model.Supplier) error
	Update(supplier *model.Supplier) error
	Delete(id uint) error
	CreateFull(req *model.SupplierRequest) error
	UpdateFull(id uint, req *model.SupplierRequest) error
	Dashboard() (map[string]int64, error)
}

type supplierService struct {
	repo repository.SupplierRepository
}

func NewSupplierService(repo repository.SupplierRepository) SupplierService {
	return &supplierService{
		repo: repo,
	}
}

func (s *supplierService) GetAll(search string, status string, page int, limit int) ([]model.Supplier, int64, error) {
	return s.repo.GetAll(search, status, page, limit)
}

func (s *supplierService) GetByID(id uint) (*model.Supplier, error) {
	return s.repo.GetByID(id)
}

func (s *supplierService) Create(supplier *model.Supplier) error {
	return s.repo.Create(supplier)
}

func (s *supplierService) CreateFull(req *model.SupplierRequest) error {
	return s.repo.CreateFull(req)
}

func (s *supplierService) Update(supplier *model.Supplier) error {
	return s.repo.Update(supplier)
}

func (s *supplierService) UpdateFull(id uint, req *model.SupplierRequest) error {
	return s.repo.UpdateFull(id, req)
}

func (s *supplierService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *supplierService) Dashboard() (map[string]int64, error) {
	return s.repo.Dashboard()
}
