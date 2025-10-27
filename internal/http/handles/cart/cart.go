package cart

import (
	"amazon/internal/domain"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RequestAdd struct {
	ProductId int64 `json:"productId" binding:"required"`
	Quantity  int64 `json:"quantity" binding:"required,min=0"`
}

type ResponseAdd struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

func AddToCart(log *slog.Logger, inter domain.CartInter) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RequestAdd
		idVal, exist := c.Get("id")
		if !exist {
			c.JSON(http.StatusNotFound, ResponseAdd{Status: "error", Error: "Not found user"})
			return
		}
		id, ok := idVal.(int64)
		if !ok {
			log.Error("unexpected id type")
			c.JSON(http.StatusInternalServerError, ResponseAdd{Status: "error", Error: "internal type error"})
			return
		}

		err := c.ShouldBindJSON(&req)
		if err != nil {
			log.Error("AddToCart", err.Error())
			c.JSON(http.StatusBadRequest, ResponseAdd{Status: "error", Error: "bad request"})
			return
		}
		err = inter.AddToCart(c, id, req.ProductId, req.Quantity)
		if err != nil {
			log.Error("AddToCart2", err.Error())
			c.JSON(http.StatusNotFound, ResponseAdd{Status: "error", Error: "server error"})
			return
		}
		c.JSON(http.StatusOK, ResponseAdd{Status: "OK"})
		return
	}
}
