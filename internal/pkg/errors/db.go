package errors

import "strings"

func IsDuplicateKey(err error) bool {
	if err == nil {
		return false
	}

	return strings.Contains(err.Error(), "SQLSTATE 23505")
}