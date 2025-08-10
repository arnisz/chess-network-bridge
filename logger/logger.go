// logger/logger.go
package logger

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"chess-network-bridge/config"
)

type Logger struct {
	level      LogLevel
	fileLogger *log.Logger
	file       *os.File
}

type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

func New(cfg config.LoggingConfig) *Logger {
	level := parseLogLevel(cfg.Level)

	var fileLogger *log.Logger
	var file *os.File

	if cfg.File != "" {
		var err error
		file, err = os.OpenFile(cfg.File, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err == nil {
			fileLogger = log.New(file, "", 0)
		}
	}

	return &Logger{
		level:      level,
		fileLogger: fileLogger,
		file:       file,
	}
}

func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(DEBUG, format, args...)
}

func (l *Logger) Info(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(WARN, format, args...)
}

func (l *Logger) Error(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}

func (l *Logger) log(level LogLevel, format string, args ...interface{}) {
	if level < l.level {
		return
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	levelStr := l.levelString(level)
	message := fmt.Sprintf(format, args...)

	logLine := fmt.Sprintf("[%s] %s: %s", timestamp, levelStr, message)

	// Console output
	if level >= ERROR {
		fmt.Fprintln(os.Stderr, logLine)
	} else {
		fmt.Println(logLine)
	}

	// File output
	if l.fileLogger != nil {
		l.fileLogger.Println(logLine)
	}
}

func (l *Logger) levelString(level LogLevel) string {
	switch level {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

func (l *Logger) Close() {
	if l.file != nil {
		l.file.Close()
	}
}

func parseLogLevel(level string) LogLevel {
	switch strings.ToLower(level) {
	case "debug":
		return DEBUG
	case "info":
		return INFO
	case "warn":
		return WARN
	case "error":
		return ERROR
	default:
		return INFO
	}

}
