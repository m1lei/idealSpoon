package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type RespErr struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

func RequireRole(roleUser string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, ok := c.Get("role")
		if !ok {
			c.JSON(http.StatusForbidden, RespErr{Status: "Error", Error: "role not exist"})
			return
		}
		role, ok := roleVal.(string)
		if role == roleUser {
			c.Next()
			return
		}
		c.JSON(http.StatusForbidden, RespErr{Status: "Error", Error: "Forbidden"})
		return
	}
}
