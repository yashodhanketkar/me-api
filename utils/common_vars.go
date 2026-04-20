package utils

import "errors"

var (
	// errors
	ErrIdRequired = errors.New("`id` required")
)

const (
	// data-types-rest-api
	ContentType     = "Content-Type"
	ContentTypeJSON = "application/json"
)
