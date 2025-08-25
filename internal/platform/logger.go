package platform

import "log"

type Logger struct{}

func NewLogger() *Logger { return &Logger{} }
func (l *Logger) Infof(format string, v ...interface{}) { log.Printf("[INFO] "+format, v...) }
func (l *Logger) Errorf(format string, v ...interface{}) { log.Printf("[ERROR] "+format, v...) }
