package models

// CRUDHandler defines the behaviour required for basic create, fetch, and
// delete operations on a model.
type CRUDHandler interface {
	Create() error
	GetByID() error
	Delete() error
}
