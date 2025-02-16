package common

import (
	"log"
	"runtime"
)

type HTTPResponse struct {
	Msg        string      `json:"_msg"`
	Status     int         `json:"_status"`
	Data       interface{} `json:"_data"`
	TotalCount int64       `json:"_totalcount"`
}

func LogWithFileInfo(message string) {
	_, file, line, _ := runtime.Caller(1) // Get caller info
	log.Printf("[%s:%d] %s\n", file, line, message)
}

var Logger = log.New(log.Writer(), "", log.LstdFlags|log.Lshortfile)
