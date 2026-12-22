package models

import "errors"

var (
	ErrNotFound      = errors.New("промокод не найден")
	ErrAlreadyExists = errors.New("промокод уже существует")
)
