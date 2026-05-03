package cli

import "fmt"

type FatalError struct {
	Code    string
	Message string
}

func (e *FatalError) Error() string {
	return fmt.Sprintf("rincon: %s: %s", e.Code, e.Message)
}

const (
	FatalBadArg      = "FATAL_ERROR_BAD_ARG"
	FatalUnsupported = "FATAL_ERROR_UNSUPPORTED"
	FatalMissing     = "FATAL_ERROR_MISSING"
	FatalUnavailable = "FATAL_ERROR_UNAVAILABLE"
	FatalNotFound    = "FATAL_ERROR_NOT_FOUND"
	FatalBadResponse = "FATAL_ERROR_BAD_RESPONSE"
)
