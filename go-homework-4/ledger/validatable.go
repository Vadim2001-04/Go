package main

// Validatable describes a value that can validate its own data.
type Validatable interface {
	Validate() error
}

// CheckValid demonstrates polymorphic validation through the Validatable interface.
func CheckValid(v Validatable) error {
	return v.Validate()
}
