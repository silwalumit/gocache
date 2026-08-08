package server

import (
	"bytes"

	"github.com/silwalumit/gocache/internal/cache"
	"github.com/silwalumit/gocache/pkg/protocol"
)

type CommandHandlerFunc func(args [][]byte, store *cache.Cache) []byte

type CommandType uint8

const (
	CmdUnknown CommandType = iota
	CmdSet
	CmdGet
	CmdDel
)

// Sparse array indexed by CommandType enum
type CommandSpec struct {
	Name    string
	MinArgs int
	MaxArgs int
	Handler CommandHandlerFunc
}

var commandTable = [...]CommandSpec{
	CmdGet: {Name: "GET", MinArgs: 1, MaxArgs: 1, Handler: getHandler},
	CmdSet: {Name: "SET", MinArgs: 2, MaxArgs: 2, Handler: setHandler},
	CmdDel: {Name: "DEL", MinArgs: 1, MaxArgs: -1, Handler: deleteHandler},
}

func ParseCommandType(b []byte) CommandType {
	switch {
	case bytes.EqualFold(b, []byte("SET")):
		return CmdSet
	case bytes.EqualFold(b, []byte("GET")):
		return CmdGet
	case bytes.EqualFold(b, []byte("DEL")):
		return CmdDel
	}
	return CmdUnknown
}

func getHandler(args [][]byte, c *cache.Cache) []byte {
	item, found := c.Get(string(args[0]))
	if !found {
		return protocol.SerializeNull()
	}

	return protocol.SerializeBulkBytes(item)

}

func setHandler(args [][]byte, c *cache.Cache) []byte {
	c.Set(string(args[0]), args[1], 0)
	return protocol.OkBytes
}

func deleteHandler(args [][]byte, c *cache.Cache) []byte {
	c.Delete(string(args[0]))
	return protocol.OkBytes
}
