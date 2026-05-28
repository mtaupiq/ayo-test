package utils

import (
	"encoding/json"
	"fmt"

	"github.com/go-playground/validator/v10"
)

// FormatValidationError converts raw validation errors into a user-friendly map
func FormatValidationError(err error) map[string]string {
	errs := make(map[string]string)

	// Handle standard validation tags (go-playground)
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			errs[e.Field()] = msgForTag(e)
		}
		return errs
	}

	// Handle mismatched JSON data types
	if unmarshalError, ok := err.(*json.UnmarshalTypeError); ok {
		errs[unmarshalError.Field] = fmt.Sprintf("Invalid data type. Expected %s, but got %s", unmarshalError.Type.String(), unmarshalError.Value)
		return errs
	}

	// Fallback for other errors
	errs["general"] = err.Error()
	return errs
}

func msgForTag(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email format"
	case "min":
		return fmt.Sprintf("Should be at least %s characters/items long", fe.Param())
	case "max":
		return fmt.Sprintf("Should be at most %s characters/items long", fe.Param())
	case "alphanum":
		return "Should contain only alphanumeric characters"
	case "numeric":
		return "Should be a numeric value"
	case "gte":
		return fmt.Sprintf("Should be greater than or equal to %s", fe.Param())
	case "lte":
		return fmt.Sprintf("Should be less than or equal to %s", fe.Param())
	case "gt":
		return fmt.Sprintf("Should be strictly greater than %s", fe.Param())
	case "datetime":
		return fmt.Sprintf("Should follow datetime format %s", fe.Param())
	}
	return fmt.Sprintf("Failed on %s validation", fe.Tag())
}
