package repository

import (
	"supplier-management/internal/database"
	"supplier-management/internal/model"
)

type SupplierRepository interface {
	GetAll(search string, status string, page int, limit int) ([]model.Supplier, int64, error)
	GetByID(id uint) (*model.Supplier, error)
	Create(supplier *model.Supplier) error
	Update(supplier *model.Supplier) error
	Delete(id uint) error
	CreateFull(req *model.SupplierRequest) error
	UpdateFull(id uint, req *model.SupplierRequest) error
	Dashboard() (map[string]int64, error)
}

type supplierRepository struct{}

func NewSupplierRepository() SupplierRepository {
	return &supplierRepository{}
}

func (r *supplierRepository) GetAll(search string, status string, page int, limit int) ([]model.Supplier, int64, error) {
	var suppliers []model.Supplier
	var total int64

	query := database.DB.Model(&model.Supplier{})

	if search != "" {
		query = query.Where("supplier_name ILIKE ?", "%"+search+"%")
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)

	offset := (page - 1) * limit

	err := query.
		Offset(offset).
		Limit(limit).
		Order("id DESC").
		Find(&suppliers).Error

	return suppliers, total, err
}

func (r *supplierRepository) GetByID(id uint) (*model.Supplier, error) {
	var supplier model.Supplier

	err := database.DB.
		Preload("Addresses").
		Preload("Contacts").
		Preload("Groups").
		Preload("Materials").
		Preload("Attributes").
		First(&supplier, id).Error

	return &supplier, err
}

func (r *supplierRepository) Create(supplier *model.Supplier) error {
	return database.DB.Create(supplier).Error
}

func (r *supplierRepository) CreateFull(req *model.SupplierRequest) error {
	tx := database.DB.Begin()

	supplier := model.Supplier{
		SupplierCode: req.SupplierCode,
		SupplierName: req.SupplierName,
		Nickname:     req.Nickname,
		Logo:         req.Logo,
		Status:       req.Status,
	}

	if err := tx.Create(&supplier).Error; err != nil {
		tx.Rollback()
		return err
	}

	for _, address := range req.Addresses {

		item := model.SupplierAddress{
			SupplierID:  supplier.ID,
			AddressName: address.AddressName,
			Address:     address.Address,
			IsMain:      address.IsMain,
		}

		if err := tx.Create(&item).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	for _, contact := range req.Contacts {

		item := model.SupplierContact{
			SupplierID:  supplier.ID,
			ContactName: contact.ContactName,
			JobPosition: contact.JobPosition,
			Email:       contact.Email,
			Phone:       contact.Phone,
			Mobile:      contact.Mobile,
			IsMain:      contact.IsMain,
		}

		if err := tx.Create(&item).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	for _, group := range req.Groups {

		item := model.SupplierGroup{
			SupplierID: supplier.ID,
			GroupID:    group.GroupID,
			Active:     true,
		}

		if err := tx.Create(&item).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	for _, material := range req.Materials {

		item := model.SupplierMaterial{
			SupplierID: supplier.ID,
			MaterialID: material.MaterialID,
			Active:     true,
		}

		if err := tx.Create(&item).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	for _, attr := range req.Attributes {

		item := model.SupplierAttribute{
			SupplierID:     supplier.ID,
			AttributeName:  attr.AttributeName,
			AttributeValue: attr.AttributeValue,
			Active:         true,
		}

		if err := tx.Create(&item).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

func (r *supplierRepository) Update(supplier *model.Supplier) error {
	return database.DB.Save(supplier).Error
}

func (r *supplierRepository) UpdateFull(id uint, req *model.SupplierRequest) error {

	tx := database.DB.Begin()

	var supplier model.Supplier

	if err := tx.First(&supplier, id).Error; err != nil {
		tx.Rollback()
		return err
	}

	supplier.SupplierCode = req.SupplierCode
	supplier.SupplierName = req.SupplierName
	supplier.Nickname = req.Nickname
	supplier.Logo = req.Logo
	supplier.Status = req.Status

	if err := tx.Save(&supplier).Error; err != nil {
		tx.Rollback()
		return err
	}

	tx.Where("supplier_id=?", supplier.ID).Delete(&model.SupplierAddress{})
	tx.Where("supplier_id=?", supplier.ID).Delete(&model.SupplierContact{})
	tx.Where("supplier_id=?", supplier.ID).Delete(&model.SupplierGroup{})
	tx.Where("supplier_id=?", supplier.ID).Delete(&model.SupplierMaterial{})
	tx.Where("supplier_id=?", supplier.ID).Delete(&model.SupplierAttribute{})

	for _, item := range req.Addresses {

		tx.Create(&model.SupplierAddress{
			SupplierID:  supplier.ID,
			AddressName: item.AddressName,
			Address:     item.Address,
			IsMain:      item.IsMain,
		})

	}

	for _, item := range req.Contacts {

		tx.Create(&model.SupplierContact{
			SupplierID:  supplier.ID,
			ContactName: item.ContactName,
			JobPosition: item.JobPosition,
			Email:       item.Email,
			Phone:       item.Phone,
			Mobile:      item.Mobile,
			IsMain:      item.IsMain,
		})

	}

	for _, item := range req.Groups {

		tx.Create(&model.SupplierGroup{
			SupplierID: supplier.ID,
			GroupID:    item.GroupID,
			Active:     true,
		})

	}

	for _, item := range req.Materials {

		tx.Create(&model.SupplierMaterial{
			SupplierID: supplier.ID,
			MaterialID: item.MaterialID,
			Active:     true,
		})

	}

	for _, item := range req.Attributes {

		tx.Create(&model.SupplierAttribute{
			SupplierID:     supplier.ID,
			AttributeName:  item.AttributeName,
			AttributeValue: item.AttributeValue,
			Active:         true,
		})

	}

	return tx.Commit().Error

}

func (r *supplierRepository) Delete(id uint) error {
	return database.DB.Delete(&model.Supplier{}, id).Error
}

func (r *supplierRepository) Dashboard() (map[string]int64, error) {

	var total int64
	var active int64
	var blocked int64
	var progress int64

	if err := database.DB.Model(&model.Supplier{}).Count(&total).Error; err != nil {
		return nil, err
	}

	if err := database.DB.Model(&model.Supplier{}).
		Where("status = ?", "ACTIVE").
		Count(&active).Error; err != nil {
		return nil, err
	}

	if err := database.DB.Model(&model.Supplier{}).
		Where("status = ?", "BLOCKED").
		Count(&blocked).Error; err != nil {
		return nil, err
	}

	if err := database.DB.Model(&model.Supplier{}).
		Where("status = ?", "IN_PROGRESS").
		Count(&progress).Error; err != nil {
		return nil, err
	}

	result := map[string]int64{
		"total_supplier":       total,
		"active_supplier":      active,
		"blocked_supplier":     blocked,
		"in_progress_supplier": progress,
	}

	return result, nil
}
