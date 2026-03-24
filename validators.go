package main

type Validator struct {
	Errors map[string]string
}

func newValidator() *Validator {
	return &Validator{Errors: make(map[string]string)}
}

func (v *Validator) Check(ok bool, field, message string) {
	if !ok {
		v.Errors[field] = message
	}
}

func (v *Validator) Valid() bool {
	return len(v.Errors) == 0
}

func between(x, min, max int) bool {
	return x >= min && x <= max
}
