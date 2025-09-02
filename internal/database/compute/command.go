package compute

const (
	UnknownCommandID = iota
	SetCommandID
	GetCommandID
	DelCommandID
)

var (
	UnknownCommand = "UNKNOWN"
	SetCommand     = "SET"
	GetCommand     = "GET"
	DeleteCommand  = "DEL"
)

var namesToId = map[string]int{
	SetCommand:    SetCommandID,
	GetCommand:    GetCommandID,
	DeleteCommand: DelCommandID,
}

func commandNameToCommandId(command string) int {
	id, found := namesToId[command]
	if !found {
		return UnknownCommandID
	}
	return id
}

const (
	setCommandArgsNumber = 2
	getCommandArgsNumber = 1
	delCommandArgsNumber = 1
)

var argsNumber = map[int]int{
	SetCommandID: setCommandArgsNumber,
	GetCommandID: getCommandArgsNumber,
	DelCommandID: delCommandArgsNumber,
}

func commandArgsNumber(commandId int) int {
	return argsNumber[commandId]
}
