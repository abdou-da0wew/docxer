package logging

import (
	"fmt"
	"log"
	"os"
	"time"
)

type Logger struct {
	traceID string
	logger  *log.Logger
}

func New(traceID string) *Logger {
	return &Logger{
		traceID: traceID,
		logger:  log.New(os.Stdout, "", 0),
	}
}

func (l *Logger) Info(op string, fields map[string]interface{}) {
	l.log("INFO", op, fields)
}

func (l *Logger) Error(op string, err error, fields map[string]interface{}) {
	if fields == nil {
		fields = make(map[string]interface{})
	}
	fields["error"] = err.Error()
	l.log("ERROR", op, fields)
}

func (l *Logger) log(level, op string, fields map[string]interface{}) {
	fields["level"] = level
	fields["op"] = op
	fields["trace_id"] = l.traceID
	fields["ts"] = time.Now().UTC().Format(time.RFC3339)
	msg := fmt.Sprintf("[%s] %s %s", level, op, formatFields(fields))
	l.logger.Println(msg)
}

func formatFields(fields map[string]interface{}) string {
	result := ""
	for k, v := range fields {
		result += fmt.Sprintf(" %s=%v", k, v)
	}
	return result
}
