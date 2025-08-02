package model

import (
	"Micro/model"

	"github.com/go-playground/validator"
)

type Projectuser struct {
	ID   int    `json:"id" gorm:"primary_key;not null" binding:"required"`
	Name string `json:"name" gorm:"type:varchar(255)"`
	User string `json:"user" gorm:"type:varchar(255);not null" binding:"required"`
	model.BaseModel
}

// Validate the fields.
func (m *Projectuser) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
