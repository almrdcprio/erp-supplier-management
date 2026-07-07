package model

type Supplier struct {
	BaseModel

	SupplierCode string `gorm:"unique"`
	SupplierName string
	Nickname     string
	Logo         string
	Status       string

	Addresses  []SupplierAddress   `gorm:"foreignKey:SupplierID"`
	Contacts   []SupplierContact   `gorm:"foreignKey:SupplierID"`
	Groups     []SupplierGroup     `gorm:"foreignKey:SupplierID"`
	Materials  []SupplierMaterial  `gorm:"foreignKey:SupplierID"`
	Attributes []SupplierAttribute `gorm:"foreignKey:SupplierID"`
}
