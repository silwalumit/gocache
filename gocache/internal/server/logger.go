package server

import "log"

type Logger struct {
	*log.Logger
}

func NewLogger(l *log.Logger) *Logger {
	return &Logger{l}
}

func (l *Logger) logf(format string, v ...any) {
	if l != nil && l.Logger != nil {
		l.Logger.Printf(format, v...)
	}
}
