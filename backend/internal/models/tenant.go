// internal/models/tenant.go
package models

type Tenant struct {
	BaseModel
	Name     string                 `json:"name" gorm:"not null" validate:"required,min=2,max=100"`
	Domain   string                 `json:"domain" gorm:"uniqueIndex" validate:"omitempty,fqdn"`
	Settings map[string]interface{} `json:"settings" gorm:"type:jsonb"`
	IsActive bool                   `json:"is_active" gorm:"default:true"`
}

type CreateTenantRequest struct {
	Name     string                 `json:"name" validate:"required,min=2,max=100"`
	Domain   string                 `json:"domain" validate:"omitempty,fqdn"`
	Settings map[string]interface{} `json:"settings"`
}
