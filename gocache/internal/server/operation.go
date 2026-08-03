package server

import (
	"errors"
	"fmt"
	"strings"

	"github.com/silwalumit/gocache/internal/cache"
)

type Operation string
type HandlerFunc func(args []string, c *cache.Cache) (any, error)

const (
	SET    Operation = "SET"
	GET    Operation = "GET"
	DELETE Operation = "DELETE"
)

type Executor struct {
	*Logger
	cache    *cache.Cache
	handlers map[Operation]HandlerFunc
}

func NewExecutor(c *cache.Cache) *Executor {
	e := &Executor{
		cache:    c,
		handlers: make(map[Operation]HandlerFunc),
	}
	e.Register(GET, getHandler)
	e.Register(SET, setHandler)
	e.Register(DELETE, deleteHandler)
	return e
}

func (e *Executor) Register(op Operation, fn HandlerFunc) {
	e.handlers[op] = fn
}

func (e *Executor) Execute(line string) (any, error) {
	parts := strings.SplitN(strings.TrimSpace(line), " ", 3)
	if parts[0] == "" {
		return nil, errors.New("empty command")
	}
	op := Operation(strings.ToUpper(parts[0]))
	e.logf("Command [%s] received", op)

	handler, ok := e.handlers[op]
	if !ok {
		return nil, fmt.Errorf("unknown command: %s", op)
	}
	return handler(parts[1:], e.cache)
}

func getHandler(args []string, c *cache.Cache) (any, error) {
	if len(args) == 0 {
		return nil, errors.New("key required")
	}
	if len(args) > 1 {
		return nil, fmt.Errorf("multiple keys: %+v provided", args)
	}
	item, found := c.Get(args[0])
	if !found {
		return nil, fmt.Errorf("key not found: %s", args[0])
	}
	return item, nil
}

func setHandler(args []string, c *cache.Cache) (any, error) {
	if len(args) < 2 {
		return nil, errors.New("key and value required")
	}
	c.Set(args[0], args[1], 0)
	return "OK", nil
}

func deleteHandler(args []string, c *cache.Cache) (any, error) {
	if len(args) == 0 {
		return nil, errors.New("key required")
	}
	c.Delete(args[0])
	return "OK", nil
}
