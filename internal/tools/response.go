package tools

type Response struct {
	Status  bool        `json:"status,omitempty"`
	Message string      `json:"Message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}
