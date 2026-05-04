package cli

import "fmt"

type FatalCode string

type FatalError struct {
	Code    FatalCode
	Message string
}

func (e FatalError) Error() string {
	return fmt.Sprintf("rincon: %s: %s", e.Code, e.Message)
}

const (
	FatalBadArg      FatalCode = "FATAL_ERROR_BAD_ARG"
	FatalUnsupported FatalCode = "FATAL_ERROR_UNSUPPORTED"
	FatalMissing     FatalCode = "FATAL_ERROR_MISSING"
	FatalUnavailable FatalCode = "FATAL_ERROR_UNAVAILABLE"
	FatalEmptyOutput FatalCode = "FATAL_ERROR_EMPTY_OUTPUT"
	FatalNotFound    FatalCode = "FATAL_ERROR_NOT_FOUND"
	FatalBadResponse FatalCode = "FATAL_ERROR_BAD_RESPONSE"
)

func (c FatalCode) String() string { return string(c) }

func (c FatalCode) With(message string) *FatalError {
	return &FatalError{Code: c, Message: message}
}
