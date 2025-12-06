package utils

import "github.com/gin-gonic/gin"

type Response struct {
	Success bool        `json:"success"`
	Error   interface{} `json:"error"`
	Data    interface{} `json:"data"`
	Count   *int64      `json:"count,omitempty"`
}

func SendSuccess(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, Response{
		Success: true,
		Error:   nil,
		Data:    data,
		Count:   nil,
	})
}

func SendSuccessWithCount(c *gin.Context, statusCode int, data interface{}, count int64) {
	c.JSON(statusCode, Response{
		Success: true,
		Error:   nil,
		Data:    data,
		Count:   &count,
	})
}

func SendError(c *gin.Context, statusCode int, errorMsg string) {
	formattedMsg := formatErrorMessage(errorMsg)
	c.JSON(statusCode, Response{
		Success: false,
		Error:   formattedMsg,
		Data:    nil,
		Count:   nil,
	})
}

func formatErrorMessage(msg string) string {
	// Handle Duplicate Entry error
	// Example: Error 1062 (23000): Duplicate entry 'G1' for key 'idx_gudang_m_code'
	if len(msg) > 10 && msg[:10] == "Error 1062" {
		// Extract value if possible
		// Simple heuristic: find '...'
		start := -1
		end := -1
		for i, char := range msg {
			if char == '\'' {
				if start == -1 {
					start = i
				} else {
					end = i
					break
				}
			}
		}

		if start != -1 && end != -1 && end > start {
			value := msg[start+1 : end]
			return "Data '" + value + "' sudah ada (Duplikat)."
		}
		return "Data sudah ada (Duplikat)."
	}

	// Handle other common errors if needed
	if msg == "record not found" {
		return "Data tidak ditemukan."
	}

	return msg
}
