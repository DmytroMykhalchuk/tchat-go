package utils

type ApiResponse struct {
	Code    int         `json:"code"`
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

var DefaultDbFailed = ApiResponse{
	Code:    500,
	Status:  "error",
	Message: "Database operation failed",
	Data:    nil,
}

var NotFoundResponse = ApiResponse{
	Code:    404,
	Status:  "error",
	Message: "Not found",
	Data:    nil,
}
