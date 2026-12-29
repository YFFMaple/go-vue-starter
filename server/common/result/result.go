package result

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const RequestIDHeader = "X-Request-ID"

func RequestID(c *gin.Context) string {
	id := c.Writer.Header().Get(RequestIDHeader)
	if id == "" {
		id = uuid.NewString()
		c.Header(RequestIDHeader, id)
	}
	return id
}

func OK(c *gin.Context, data any) {
	c.JSON(200, gin.H{"code": 0, "message": "操作成功", "data": data})
}

func Fail(c *gin.Context, status int, code, message string) {
	c.Set("errorCode", code)
	c.AbortWithStatusJSON(status, ErrorBody(status, code, message, RequestID(c)))
}

func ErrorBody(status int, code, message, requestID string) gin.H {
	return gin.H{
		"code": status, "message": message, "data": nil,
		"errorCode": code, "requestId": requestID,
	}
}

func Internal(c *gin.Context) {
	Fail(c, 500, "INTERNAL_ERROR", "服务异常")
}
