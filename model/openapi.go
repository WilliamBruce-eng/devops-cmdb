package model

import "encoding/json"

//应用
type OpenApiService struct {
	ID       int             `json:"id" `
	Name     string          `json:"name"`
	ParentId int             `json:"parent_id"`
	Config   json.RawMessage `json:"config" gorm:"type:jsonb;not null;default:'{}'"`
}
