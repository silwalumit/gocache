package server

import (
	"context"
	"fmt"
	"io"
	"net"

	"github.com/silwalumit/gocache/pkg/protocol"
)

type Server struct {
	*Logger
	dispatcher *Dispatcher
	addr       string
}

func New(addr string, d *Dispatcher) *Server {
	return &Server{
		addr:       addr,
		dispatcher: d,
	}
}

func (s *Server) SetLogger(l *Logger) {
	s.Logger = l
	// s.dispatcher.Logger = l
}

func (s *Server) Start(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	go func() {
		<-ctx.Done()
		listener.Close()
		s.logf("Disconnecting server ...")
	}()
	s.logf("Accepting connections")
	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			continue
		}
		s.logf("Client %s connected", conn.RemoteAddr())
		go s.handleConnection(ctx, conn)
	}
}

func (s *Server) handleConnection(ctx context.Context, conn net.Conn) {
	defer conn.Close()
	done := make(chan struct{})
	defer close(done)

	r := protocol.NewReader(conn)

	go func() {
		select {
		case <-ctx.Done():
			s.logf("closing connection: %v", conn.RemoteAddr())
			conn.Close()
		case <-done:
			s.logf("client disconnected: %v", conn.RemoteAddr())
		}
	}()

	for {
		val, err := r.ReadValue()
		if err != nil {
			if err == io.EOF {
				return
			}
			conn.Write(protocol.SerializeError("ERR protocol error"))
			return
		}

		response := s.dispatcher.Dispatch(val)
		conn.Write(response)
	}
}
