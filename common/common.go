package common

import (
	"encoding/hex"
	"fmt"
	"log"
	"runtime"
	"strings"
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

const (
	GROCERY = "grocery_list"
)

var Logger = log.New(log.Writer(), "", log.LstdFlags|log.Lshortfile)

// Helper function to extract columns and placeholders
func ExtractInsertComponents(payload map[string]interface{}) ([]string, []string, []interface{}) {
	keys := make([]string, 0)
	placeholders := make([]string, 0)
	values := make([]interface{}, 0)

	for k, v := range payload {
		keys = append(keys, k)
		placeholders = append(placeholders, "?") // SQL placeholder
		values = append(values, v)               // Store values
	}

	return keys, placeholders, values
}

func ConvertBinaryToUUID(binUUID []byte) string {
	if len(binUUID) != 16 {
		return "" // Return empty if not a valid 16-byte UUID
	}
	hexStr := hex.EncodeToString(binUUID)
	return fmt.Sprintf("%s-%s-%s-%s-%s", hexStr[0:8], hexStr[8:12], hexStr[12:16], hexStr[16:20], hexStr[20:])
}

func ConstructDBColumns(db_fields []string) string {
	if len(db_fields) == 0 {
		return "*"
	}
	return strings.Join(db_fields, ",")
}
