package database

import (
	"errors"

	"kvdatabase/internal/database/compute"
)

type computeLayer interface {
	Parse(queryStr string) (compute.Query, error)
}

type storageLayer interface {
	Set(key, value string)
	Get(key string) (string, error)
	Del(key string)
}

type Database struct {
	computeLayer computeLayer
	storageLayer storageLayer
}

func New(computeLayer computeLayer, storageLayer storageLayer) (*Database, error) {
	if computeLayer == nil {
		return nil, errors.New("compute layer is nil")
	}

	if storageLayer == nil {
		return nil, errors.New("storage layer is nil")
	}

	return &Database{
		computeLayer: computeLayer,
		storageLayer: storageLayer,
	}, nil
}
