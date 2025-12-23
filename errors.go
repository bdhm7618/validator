package validator

import "fmt"

// FieldError represents a validation error for one field
type FieldError struct {
    Field string
    Rule  string
    Msg   string
}

func (e FieldError) Error() string {
    return fmt.Sprintf("%s: %s", e.Field, e.Msg)
}

// ValidationError wraps multiple FieldErrors
type ValidationError struct {
    Errors []FieldError
}

func (e ValidationError) Error() string {
    return "validation failed"
}

// Allow errors.Is / As to work
func (e ValidationError) Is(target error) bool {
    _, ok := target.(ValidationError)
    return ok
}
