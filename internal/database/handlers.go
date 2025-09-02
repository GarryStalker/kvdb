package database

import (
	"errors"
	"log/slog"

	"kvdatabase/internal/database/compute"
)

func (db *Database) HandleQuery(queryStr string) (string, error) {
	slog.Debug("Handle Query",
		slog.String("queryStr", queryStr))

	query, err := db.computeLayer.Parse(queryStr)
	if err != nil {
		slog.Error("Error parsing query string",
			slog.String("queryStr", queryStr))
		return "", err
	}

	switch query.CommandId() {
	case compute.SetCommandID:
		return db.handleSetQuery(query), nil
	case compute.GetCommandID:
		value, err := db.handleGetQuery(query)
		if err != nil {
			slog.Error("Error getting query value",
				slog.String("queryStr", queryStr))
			return "", err
		}
		return value, nil
	case compute.DelCommandID:
		return db.handleDelQuery(query), nil
	}

	return "", errors.New("unknown command")
}

func (db *Database) handleSetQuery(query compute.Query) string {
	args := query.Args()
	db.storageLayer.Set(args[0], args[1])

	return "OK"
}

func (db *Database) handleGetQuery(query compute.Query) (string, error) {
	args := query.Args()
	value, err := db.storageLayer.Get(args[0])
	if err != nil {
		return "", err
	}

	return value, nil
}

func (db *Database) handleDelQuery(query compute.Query) string {
	args := query.Args()
	db.storageLayer.Del(args[0])

	return "OK"
}
