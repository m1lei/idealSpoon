package auth

import (
	"amazon/internal/utils"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type RequestReg struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=5,max=20"`
}

type RequestLog struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=5,max=20"`
}

type Response struct {
	Status string `json:"status"`
	Token  string `json:"token,omitempty"`
	Error  string `json:"error,omitempty"`
}

type Auth interface {
	SaveUser(email string, password string) (int64, error)
	FindUser(email string) (int64, string, string, error)
}

func Register(log *slog.Logger, auth Auth) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RequestReg
		err := c.ShouldBindJSON(&req)
		if err != nil {
			c.JSON(http.StatusBadRequest, Response{Status: "Error", Error: "bad request"})
			return
		}

		hash, err := hashPsw(req.Password)
		if err != nil {
			c.JSON(http.StatusConflict, Response{Status: "Error", Error: "Falid hash"})
			return
		}

		id, err := auth.SaveUser(req.Email, hash)
		if err != nil {
			c.JSON(http.StatusInternalServerError, Response{Status: "Error", Error: "Email alredy exist"})
			return
		}
		var role string
		role = "user"
		if req.Email == "KasaneTeto@gmail.com" {
			role = "admin"
		}
		token, err := utils.MakeJWT(id, role)
		if err != nil {
			c.JSON(http.StatusInternalServerError, Response{Status: "Error", Error: "Falid make token, go to login"})
			return
		}

		c.JSON(http.StatusCreated, Response{Status: "ok", Token: token})
		return
	}
}

func Login(log *slog.Logger, auth Auth) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RequestLog
		err := c.ShouldBindJSON(&req)
		if err != nil {
			c.JSON(http.StatusBadRequest, Response{Status: "Error", Error: "bad request"})
			return
		}
		id, hash, role, err := auth.FindUser(req.Email)
		if err != nil {
			log.Error(err.Error())
			c.JSON(http.StatusInternalServerError, Response{Status: "Error", Error: "Falid find user"})
			return
		}

		err = checkPassword(hash, req.Password)
		if err != nil {
			c.JSON(http.StatusUnauthorized, Response{Status: "Error", Error: "invalid password"})
			return
		}

		token, err := utils.MakeJWT(id, role)
		if err != nil {
			c.JSON(http.StatusInternalServerError, Response{Status: "Error", Error: "Falid make token, go to login"})
			return
		}
		c.JSON(http.StatusOK, Response{Status: "ok", Token: token})
		return
	}
}

func hashPsw(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(b), err
}

func checkPassword(hash, pw string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw))
}
