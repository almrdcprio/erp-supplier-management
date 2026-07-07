package model

type SupplierAttribute struct {
	BaseModel

	SupplierID     uint
	AttributeName  string
	AttributeValue string
	Active         bool
}
