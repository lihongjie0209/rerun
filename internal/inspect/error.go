package inspect

import "fmt"

// Error is a failed docker inspect invocation.
type Error struct {
	Err    error
	Stdout string
	Stderr string
	Code   int
}

func (e *Error) Error() string {
	if e == nil {
		return "inspect: error"
	}
	if e.Stderr != "" {
		return e.Stderr
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return fmt.Sprintf("docker inspect failed with code %d", e.Code)
}

func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}
