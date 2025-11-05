package lib

import (
	"github.com/gin-gonic/gin"
)

// Получить id пользователя из контекста
func ParsIdFromContext(c *gin.Context) (int64, string) {
	idVal, exist := c.Get("id")
	if !exist {
		return 0, "user not found"
	}
	id, ok := idVal.(int64)
	if !ok {
		return 0, "истек срок токена"
	}
	return id, ""
}
