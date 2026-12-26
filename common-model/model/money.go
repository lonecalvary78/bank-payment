package model

import (
	"common-validator/validator"

	"github.com/shopspring/decimal"
)

type Money struct {
	CurrencyCode string          `json:"currency,omitempty" validate:"required"`
	Amount       decimal.Decimal `json:"amount,omitempty" validate:"required,dgt=0,dscale=2"`
}

func (m *Money) Validate() error {
	return validator.New().Struct(m)
}
