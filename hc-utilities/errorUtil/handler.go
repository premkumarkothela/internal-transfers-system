package errorutil

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetMessage fetches message from cache based on code and language
func GetMessage(code string, lang string) string {
	if langMap, exists := MessageCache[code]; exists {
		if msg, ok := langMap[lang]; ok {
			return msg
		}
	}
	return "Unknown error (" + code + ")"
}

// SendError sends structured error with message code
func SendError(c *gin.Context, status int, code string, lang string) {
	c.JSON(status, StandardResponse{
		Status: status,
		ResponseCodes: []ApplMessage{
			{Code: code, Message: GetMessage(code, lang)},
		},
	})
}

// SendSuccess sends success with optional payload
func SendSuccess(c *gin.Context, payload interface{}, code string, lang string) {
	c.JSON(http.StatusOK, StandardResponse{
		Status: http.StatusOK,
		ResponseCodes: []ApplMessage{
			{Code: code, Message: GetMessage(code, lang)},
		},
		Payload: payload,
	})
}
