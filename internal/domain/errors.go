package domain

import "errors"

var (
	ErrNotFound       = errors.New("resource not found")
	ErrInvalidInput   = errors.New("invalid input")
	ErrProcessing     = errors.New("processing error")
	ErrNoFile         = errors.New("no file provided")
	ErrInvalidFormat  = errors.New("invalid file format")
	ErrAlreadyExists  = errors.New("resource already exists")
)
