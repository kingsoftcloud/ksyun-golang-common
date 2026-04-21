package errs

import (
	"errors"
	"fmt"
)

// recover错误，转string
func ErrorToString(r interface{}) string {
	switch v := r.(type) {
	case error:
		return v.Error()
	default:
		return r.(string)
	}
}

// WrapErr wraps an error with message
func WrapErr(err error, message string) error {
	if err == nil {
		return nil
	}
	return errors.New(message + ", " + err.Error())
}

// Wrap returns an error that wraps err with given message.
func Wrap(err error, message string) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("%s: %w", message, err)
}

// Wrapf returns an error that wraps err with given format and args.
func Wrapf(err error, format string, args ...interface{}) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), err)
}
