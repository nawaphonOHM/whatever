package postgres

import "errors"

var ErrNilClient = errors.New("postgres client is not initialized")
