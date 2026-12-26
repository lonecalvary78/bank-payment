package model

import (
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestValidatingMoneyDataType(t *testing.T) {
	t.Run("with all empty", func(t *testing.T) {
		paidAmount := Money{}
		err := paidAmount.Validate()
		var validationErrors validator.ValidationErrors
		require.Error(t, err)
		require.ErrorAs(t, err, &validationErrors)
		require.Contains(t, validationErrors[0].Error(), "Field validation for 'CurrencyCode' failed on the 'required' tag")
		require.Contains(t, validationErrors[1].Error(), "Field validation for 'Amount' failed on the 'required' tag")
	})
}
