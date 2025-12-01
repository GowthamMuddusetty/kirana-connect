package utils

type HTTPResponse struct {
	Msg        string      `json:"_msg"`
	Status     int         `json:"_status"`
	Data       interface{} `json:"_data"`
	TotalCount int64       `json:"_totalcount"`
}

// Constant table names (if needed elsewhere)
const (
	GROCERY = "grocery_list"
)
