package middleware

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"starter/common/result"
	"starter/model"
	"starter/service"
)

func AuthError(c *gin.Context, err error) {
	if errors.Is(err, model.ErrDenied) {
		result.Fail(c, 401, "UNAUTHORIZED", "认证失败")
		return
	}
	result.Internal(c)
}

func Require(auth *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, raw, ok := strings.Cut(c.GetHeader("Authorization"), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") {
			AuthError(c, model.ErrDenied)
			return
		}
		id, sid, err := auth.Authenticate(c.Request.Context(), raw)
		if err != nil {
			AuthError(c, err)
			return
		}
		c.Set("userID", id)
		c.Set("sessionID", sid)
		c.Next()
	}

}
