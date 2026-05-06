package utils

import "errors"

var (
	// errors
	ErrIdRequired    = errors.New("`id` required")
	ErrPasswordEmpty = errors.New("password can't be empty")
)

const (
	// data-types-rest-api
	ContentType     = "Content-Type"
	ContentTypeJSON = "application/json"
)
