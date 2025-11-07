package me

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Me interface {
	FindUserById(id int64) (string, string, error)
}
type ResponseMe struct {
	Email     string `json:"email"`
	CreatedAt string `json:"createdAt"`
	Role      string `json:"role"`
	Id        int64  `json:"id"`
}
type ErrResp struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

// Me godoc
// @Summary Вернуть информацию о пользователе
// @Description Возвращет информацию о пользователе
// @Tags auth
// @Produce json
// @Security BearyAuth
// @Success 200 {object} ResponseMe
// @Failure 404 {object} ErrResp
// @Failure 500 {object} ErrResp
func MeHandler(log *slog.Logger, me Me) gin.HandlerFunc {
	return func(c *gin.Context) {
		idVal, exist := c.Get("id")
		if !exist {
			c.JSON(http.StatusNotFound, ErrResp{Status: "error", Error: "Not Found user"})
			return
		}
		id, ok := idVal.(int64)
		if !ok {
			log.Error("unexpected id type")
			c.JSON(http.StatusInternalServerError, ErrResp{Status: "error", Error: "internal type error"})
			return
		}

		email, createdAt, err := me.FindUserById(id)
		if err != nil {
			log.Error("Falid to user by id", err)
			c.JSON(http.StatusInternalServerError, ErrResp{Status: "error", Error: "Internal Server Error"})
			return
		}
		roleVal, exisct := c.Get("role")
		if !exisct {
			log.Error("Falid find role", err)
			c.JSON(http.StatusInternalServerError, ErrResp{Status: "error", Error: "Internal Server Error"})
		}
		role, ok := roleVal.(string)
		if !ok {
			log.Error("unexpected role type")
			c.JSON(http.StatusInternalServerError, ErrResp{Status: "error", Error: "internal type error"})
		}

		c.JSON(http.StatusOK, ResponseMe{Email: email, CreatedAt: createdAt, Role: role, Id: id})
		return
	}
}
