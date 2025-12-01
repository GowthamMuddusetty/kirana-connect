package utils

import "strings"

// ExtractInsertComponents takes a map payload and builds keys, placeholders, and values.
func ExtractInsertComponents(payload map[string]interface{}) ([]string, []string, []interface{}) {
	keys := make([]string, 0)
	placeholders := make([]string, 0)
	values := make([]interface{}, 0)

	for k, v := range payload {
		keys = append(keys, k)
		placeholders = append(placeholders, "?")
		values = append(values, v)
	}

	return keys, placeholders, values
}

// ConstructDBColumns creates a comma-separated list for SQL select.
func ConstructDBColumns(dbFields []string) string {
	if len(dbFields) == 0 {
		return "*"
	}
	return strings.Join(dbFields, ",")
}
