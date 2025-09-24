package define

// 定义请求体结构
type ChatRequest struct {
	Message string `json:"message" binding:"required"`
	UserID  string `json:"user_id"`
}

// 定义响应体结构
type ChatResponse struct {
	Reply  string `json:"reply"`
	Status int    `json:"status"`
	Error  string `json:"error,omitempty"`
}
