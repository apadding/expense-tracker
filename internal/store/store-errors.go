package store

import "errors"

var (
	// ErrNotFound is returned when an entity does not exist
	ErrNotFound = errors.New("store: entity not found")

	// ErrAlreadyExists is returned when creating a duplicate entity
	ErrAlreadyExists = errors.New("store: entity already exists")

	// ErrInvalidID is returned when an ID is empty or malformed
	ErrInvalidID = errors.New("store: invalid id")

	// ErrConflict is returned when an update violates store constraints
	ErrConflict = errors.New("store: conflict")

	// ErrPersistence is returned when data cannot be saved
	ErrPersistence = errors.New("store: persistence error")
)
