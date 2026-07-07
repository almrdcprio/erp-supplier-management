package model

type SupplierAddress struct {
	BaseModel

	SupplierID  uint
	AddressName string
	Address     string
	IsMain      bool
}
