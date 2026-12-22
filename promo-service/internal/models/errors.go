package models

import "errors"

var (
	ErrOrderConflict = errors.New("к заказу уже применён промокод с другими параметрами")
	ErrDisabled      = errors.New("промокод отключён")
	ErrExpired       = errors.New("срок действия промокода истёк")
	ErrLimit         = errors.New("лимит активаций исчерпан")
	ErrNotFound      = errors.New("промокод не найден")
	ErrAlreadyExists = errors.New("промокод уже существует")
)
