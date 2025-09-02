package storage

import "errors"

var ErrNotFound = errors.New("key not found")

type Storage struct {
	Data map[string]string
}

func NewStorage() *Storage {
	return &Storage{
		Data: make(map[string]string),
	}
}

func (s *Storage) Set(key, value string) {
	s.Data[key] = value
}

func (s *Storage) Get(key string) (string, error) {
	value, ok := s.Data[key]
	if !ok {
		return "", ErrNotFound
	}

	return value, nil
}

func (s *Storage) Del(key string) {
	delete(s.Data, key)
}
