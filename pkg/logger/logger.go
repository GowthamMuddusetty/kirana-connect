package logger

import (
	"log"
	"runtime"
)

var Logger = log.New(log.Writer(), "", log.LstdFlags|log.Lshortfile)

// LogWithFileInfo prints a message with the file and line number.
func LogWithFileInfo(message string) {
	_, file, line, _ := runtime.Caller(1)
	Logger.Printf("[%s:%d] %s\n", file, line, message)
}
