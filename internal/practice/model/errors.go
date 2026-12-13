package model

import "errors"

var (
    ErrNotFound = errors.New("practice session not found")
    ErrInvalidStatus = errors.New("practice session has invalid status")
    ErrInvalidInput = errors.New("invalid practice session input")
)