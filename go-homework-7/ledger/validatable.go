package ledger

// Validatable describes a value that can validate its own data.
type Validatable interface {
	Validate() error
}

// CheckValid validates any value that implements Validatable.
func CheckValid(v Validatable) error {
	return v.Validate()
}
