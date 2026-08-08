package server

import (
	"github.com/silwalumit/gocache/internal/cache"
	"github.com/silwalumit/gocache/pkg/protocol"
)

type Dispatcher struct {
	store *cache.Cache
}

func NewDispatcher(store *cache.Cache) *Dispatcher {
	return &Dispatcher{store: store}
}

func (d *Dispatcher) Dispatch(val protocol.Value) []byte {
	if val.Type != protocol.Array || len(val.Items) == 0 {
		return protocol.SerializeError("ERR expected command array")
	}
	cType := ParseCommandType(val.Items[0].Raw)

	if cType == CmdUnknown || int(cType) >= len(commandTable) {
		return protocol.SerializeError("ERR unknown command '" + string(val.Items[0].Raw) + "'")
	}

	spec := commandTable[cType]
	if spec.Handler == nil {
		return protocol.SerializeError("ERR command not implemented")
	}

	// Extract arguments
	args := make([][]byte, len(val.Items)-1)
	for i, elem := range val.Items[1:] {
		args[i] = elem.Raw
	}
	argCount := len(args)

	if argCount < spec.MinArgs {
		return protocol.SerializeError("ERR wrong number of arguments for '" + spec.Name + "' command")
	}
	if argCount > spec.MaxArgs {
		return protocol.SerializeError("ERR wrong number of arguments for '" + spec.Name + "' command")
	}
	return spec.Handler(args, d.store)
}
