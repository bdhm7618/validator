package validator


var ErrValidation = ValidationError{}

func Validate(data map[string]any, rules ...Rule) error {
    var fieldErrors []FieldError

    for _, rule := range rules {
        if fe := rule(data); fe != nil {
            fieldErrors = append(fieldErrors, *fe)
        }
    }

    if len(fieldErrors) > 0 {
        return ValidationError{Errors: fieldErrors}
    }

    return nil
}
