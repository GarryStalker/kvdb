package compute

import (
	"errors"
	"log/slog"
	"strings"
)

var (
	errEmptyQuery       = errors.New("empty query")
	errInvalidCommand   = errors.New("invalid command")
	errInvalidArguments = errors.New("invalid arguments")
)

type Compute struct{}

func NewCompute() *Compute {
	return &Compute{}
}

func (c *Compute) Parse(queryStr string) (Query, error) {
	tokens := strings.Fields(queryStr)
	if len(tokens) == 0 {
		slog.Error("empty query", "queryStr", queryStr)
		return Query{}, errEmptyQuery
	}

	command := tokens[0]
	commandId := commandNameToCommandId(command)
	if commandId == UnknownCommandID {
		slog.Error("invalid command",
			slog.String("command", command))

		return Query{}, errInvalidCommand
	}

	query := NewQuery(commandId, tokens[1:])
	argumentsNumber := commandArgsNumber(commandId)
	if len(query.Args()) != argumentsNumber {
		slog.Error("invalid arguments",
			slog.Any("query args", query.Args()))

		return Query{}, errInvalidArguments
	}

	return query, nil
}
