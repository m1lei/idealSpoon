package middleware

import (
	"amazon/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RespErr struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

func RequireRole(roleUser string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tok := utils.ValidJWT(c)

		var rol string
		_, rol, err := utils.ParseJWT(tok)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, RespErr{Status: "Error", Error: "role not exist"})
			return
		}
		if rol == roleUser {
			c.Next()
			return
		}

		c.AbortWithStatusJSON(http.StatusForbidden, RespErr{Status: "Error", Error: "Forbidden"})
		return
	}
}
