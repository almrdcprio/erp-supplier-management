package model

type SupplierGroup struct {
	BaseModel

	SupplierID uint
	GroupID    uint
	Active     bool
}
