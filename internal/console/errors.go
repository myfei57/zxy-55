package console

import "fmt"

func errNotFound(kind string) error {
	return fmt.Errorf("%s not found", kind)
}

func errLimits(label string, max int) error {
	return fmt.Errorf("%s exceeds limit %d", label, max)
}

func errOutOfRange(label string, value, max float64) error {
	return fmt.Errorf("%s %v out of range 0..%v", label, value, max)
}
