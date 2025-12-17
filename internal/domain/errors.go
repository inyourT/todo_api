package domain

import "errors"

var (
	ErrValidation               = errors.New("validator error")
	ErrCustomerCodeAlReadyExist = errors.New("customer code already exists")
	ErrCustomerNotFound         = errors.New("customer not found")
	ErrInternalServer           = errors.New("internal server error")
)
