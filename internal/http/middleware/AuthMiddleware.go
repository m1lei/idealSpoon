package middleware

import (
	"amazon/internal/utils"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrResp struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

func AuthMiddleware(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		tok := utils.ValidJWT(c)

		id, rol, err := utils.ParseJWT(tok)
		log.Info("tok", tok, "id", id, "role", rol)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrResp{Status: err.Error(), Error: "invalid token"})
			return
		}
		log.Info("AuthMiddleware, id", id, "role", rol, "АВТО", c.GetHeader("Authorization"))
		c.Set("id", id)
		c.Set("role", rol)
		c.Next()

	}
}
