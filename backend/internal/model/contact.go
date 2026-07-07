package model

type SupplierContact struct {
	BaseModel

	SupplierID  uint
	ContactName string
	JobPosition string
	Email       string
	Phone       string
	Mobile      string
	IsMain      bool
}
