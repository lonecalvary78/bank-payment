package validator

import (
	"fmt"
	"reflect"

	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

// New - validator constructor
func New() *validator.Validate {
	defaultValidator := validator.New(validator.WithRequiredStructEnabled())
	return customizedForHandlingDecimalType(*defaultValidator)
}

// customizedForHandlingDecimalType - register the validation for demical type
func customizedForHandlingDecimalType(defaultValidator validator.Validate) *validator.Validate {
	defaultValidator.RegisterCustomTypeFunc(func(field reflect.Value) interface{} {
		if val, ok := field.Interface().(decimal.Decimal); ok {
			if val.IsZero() {
				return nil
			}
			return val.String()
		}
		return nil
	}, decimal.Decimal{})
	_ = defaultValidator.RegisterValidation("dgt", func(fieldLevel validator.FieldLevel) bool {
		val, ok := fieldLevel.Top().FieldByName(fieldLevel.FieldName()).Interface().(decimal.Decimal)
		if !ok {
			return false
		}
		target, err := decimal.NewFromString(fieldLevel.Param())
		if err != nil {
			return false
		}
		return val.GreaterThan(target)
	})
	_ = defaultValidator.RegisterValidation("dscale", func(fieldLevel validator.FieldLevel) bool {
		val, ok := fieldLevel.Top().FieldByName(fieldLevel.FieldName()).Interface().(decimal.Decimal)
		if !ok {
			return false
		}
		var maxScale int32
		_, _ = fmt.Sscanf(fieldLevel.Param(), "%d", &maxScale)
		return -val.Exponent() <= maxScale
	})
	return &defaultValidator
}
