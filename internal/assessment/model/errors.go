package model

import "errors"

var (
    ErrNotFound = errors.New("speech assessment not found")
    ErrInvalidInput = errors.New("invalid speech assessment input")
    ErrInvalidStatus = errors.New("invalid speech assessment status")
)