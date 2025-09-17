// gum/errors.go

package gum

import "fmt"

// ErrUnknownFlag is returned when the parser encounters a flag that has not been defined.
type ErrUnknownFlag struct {
	Name string
}

func (e ErrUnknownFlag) Error() string {
	return fmt.Sprintf("unknown flag: %s", e.Name)
}

// ErrMissingValue is returned when a flag that requires a value is provided without one.
type ErrMissingValue struct {
	Name string
}

func (e ErrMissingValue) Error() string {
	return fmt.Sprintf("flag needs an argument: %s", e.Name)
}