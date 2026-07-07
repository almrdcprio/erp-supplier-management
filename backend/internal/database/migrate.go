package database

import "supplier-management/internal/model"

func AutoMigrate() {

	DB.AutoMigrate(
		&model.Supplier{},
		&model.SupplierAddress{},
		&model.SupplierContact{},
		&model.Group{},
		&model.SupplierGroup{},
		&model.Material{},
		&model.SupplierMaterial{},
		&model.SupplierAttribute{},
	)
}
