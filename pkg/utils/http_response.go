package utils

type HTTPResponse struct {
	Msg        string      `json:"_msg"`
	Status     int         `json:"_status"`
	Data       interface{} `json:"_data,omitempty"`
	TotalCount int64       `json:"_totalcount,omitempty"`
}

// Table name constants
const (
	GROCERY = "grocery_list"
	USERS   = "users"
)
