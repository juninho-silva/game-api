package apiresponse

import "github.com/gin-gonic/gin"

type APIResponse struct {
	OK      bool        `json:"ok"`
	Message string      `json:"message"`
	Payload interface{} `json:"payload"`
	Error   string      `json:"error"`
}

func SendSuccess(ctx *gin.Context, code int, message string, payload interface{}) {
	ctx.JSON(code, APIResponse{
		OK:      true,
		Message: message,
		Payload: payload,
	})
}

func SendError(ctx *gin.Context, code int, msg string, err error) {
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}

	ctx.JSON(code, APIResponse{
		OK:      false,
		Message: msg,
		Error:   errMsg,
	})
}
