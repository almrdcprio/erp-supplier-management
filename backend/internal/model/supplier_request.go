package model

type SupplierRequest struct {
	SupplierCode string `json:"supplier_code"`
	SupplierName string `json:"supplier_name"`
	Nickname     string `json:"nickname"`
	Logo         string `json:"logo"`
	Status       string `json:"status"`

	Addresses  []SupplierAddressRequest   `json:"addresses"`
	Contacts   []SupplierContactRequest   `json:"contacts"`
	Groups     []SupplierGroupRequest     `json:"groups"`
	Materials  []SupplierMaterialRequest  `json:"materials"`
	Attributes []SupplierAttributeRequest `json:"attributes"`
}

type SupplierAddressRequest struct {
	AddressName string `json:"address_name"`
	Address     string `json:"address"`
	IsMain      bool   `json:"is_main"`
}

type SupplierContactRequest struct {
	ContactName string `json:"contact_name"`
	JobPosition string `json:"job_position"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Mobile      string `json:"mobile"`
	IsMain      bool   `json:"is_main"`
}

type SupplierGroupRequest struct {
	GroupID uint `json:"group_id"`
}

type SupplierMaterialRequest struct {
	MaterialID uint `json:"material_id"`
}

type SupplierAttributeRequest struct {
	AttributeName  string `json:"attribute_name"`
	AttributeValue string `json:"attribute_value"`
}
