package logger

import (
	"fmt"
	"os"
)

type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

type Logger struct {
	level Level
}

func NewLogger(level string) *Logger {
	l := INFO
	switch level {
	case "debug":
		l = DEBUG
	case "warn":
		l = WARN
	case "error":
		l = ERROR
	}
	return &Logger{level: l}
}

func (l *Logger) Debug(format string, args ...interface{}) {
	if l.level <= DEBUG {
		fmt.Fprintf(os.Stderr, "[DEBUG] "+format+"\n", args...)
	}
}

func (l *Logger) Info(format string, args ...interface{}) {
	if l.level <= INFO {
		fmt.Fprintf(os.Stderr, "[INFO] "+format+"\n", args...)
	}
}

func (l *Logger) Warn(format string, args ...interface{}) {
	if l.level <= WARN {
		fmt.Fprintf(os.Stderr, "[WARN] "+format+"\n", args...)
	}
}

func (l *Logger) Error(format string, args ...interface{}) {
	if l.level <= ERROR {
		fmt.Fprintf(os.Stderr, "[ERROR] "+format+"\n", args...)
	}
}
