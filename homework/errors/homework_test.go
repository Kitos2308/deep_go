package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// go test -v homework_test.go

type MultiError struct {
	Errors []error
}

func (e *MultiError) Error() string {
	// need to implement
	var messages []string

	for _, err := range e.Errors {
		messages = append(messages, err.Error())
	}
	StringMsg := strings.Join(messages, "\t* ")
	StringNumError := fmt.Sprintf("%d errors occured:\n\t* ", len(messages))
	return StringNumError + StringMsg + "\n"
}

func Append(err error, errs ...error) *MultiError {
	// need to implement
	var result *MultiError

	if err != nil {
		if merr, ok := err.(*MultiError); ok {
			result = merr
		} else {
			result = &MultiError{
				Errors: []error{err},
			}
		}
	} else {
		result = new(MultiError)
	}
	for _, e := range errs {
		if e != nil {
			result.Errors = append(result.Errors, e)
		}
	}
	return result
}

func TestMultiError(t *testing.T) {
	var err error
	err = Append(err, errors.New("error 1"))
	err = Append(err, errors.New("error 2"))

	expectedMessage := "2 errors occured:\n\t* error 1\t* error 2\n"
	assert.EqualError(t, err, expectedMessage)
}
