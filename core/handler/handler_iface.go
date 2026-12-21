package handler

type Handler interface {
	Handle(content []byte) error
	Description() string
}