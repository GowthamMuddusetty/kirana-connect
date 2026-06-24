package utils

import "strings"

// ConstructDBColumns creates a comma-separated list for SQL select.
func ConstructDBColumns(dbFields []string) string {
	if len(dbFields) == 0 {
		return "*"
	}
	return strings.Join(dbFields, ",")
}
