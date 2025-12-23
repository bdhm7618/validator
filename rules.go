package validator

import (
    "fmt"
    "regexp"
)

type Rule func(data map[string]any) *FieldError

func Email(field string) Rule {
    re := regexp.MustCompile(`^[^@]+@[^@]+\.[^@]+$`)

    return func(data map[string]any) *FieldError {
        val, ok := data[field].(string)
        if !ok || !re.MatchString(val) {
            return &FieldError{
                Field: field,
                Rule:  "email",
                Msg:   "must be a valid email",
            }
        }
        return nil
    }
}


func MinLen(field string, min int) Rule {
    return func(data map[string]any) *FieldError {
        val, ok := data[field].(string)
        if !ok || len(val) < min {
            return &FieldError{
                Field: field,
                Rule:  "min",
                Msg:   fmt.Sprintf("must be at least %d characters", min),
            }
        }
        return nil
    }
}


func Required(field string) Rule {
    return func(data map[string]any) *FieldError {
        val, ok := data[field]
        if !ok || val == nil || val == "" {
            return &FieldError{
                Field: field,
                Rule:  "required",
                Msg:   "is required",
            }
        }
        return nil
    }
}
