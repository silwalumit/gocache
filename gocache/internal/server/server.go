package server

import (
	"bufio"
	"context"
	"fmt"
	"net"
)

type Server struct {
	*Logger
	executor *Executor
	addr     string
}

func New(addr string, e *Executor) *Server {
	return &Server{
		addr:     addr,
		executor: e,
	}
}

func (s *Server) SetLogger(l *Logger) {
	s.Logger = l
	s.executor.Logger = l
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

	scanner := bufio.NewScanner(conn)
	writer := bufio.NewWriter(conn)
	go func() {
		select {
		case <-ctx.Done():
			s.logf("closing connection: %v", conn.RemoteAddr())
			conn.Close()
		case <-done:
			s.logf("client disconnected: %v", conn.RemoteAddr())
		}
	}()

	for scanner.Scan() {
		val, err := s.executor.Execute(scanner.Text())
		if err != nil {
			fmt.Fprintf(writer, "ERR %v\n", err)
			writer.Flush()
			continue
		}
		fmt.Fprintf(writer, "%v\n", val)
		writer.Flush()
	}

}
