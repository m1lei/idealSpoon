package cart

import (
	"amazon/internal/domain"
	"amazon/internal/lib"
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

		id, exist := lib.ParsIdFromContext(c)
		if exist != "" {
			c.JSON(http.StatusBadRequest, ResponseAdd{
				Status: "Error",
				Error:  exist,
			})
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

type ResponseRemove struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

func RemoveCart(log *slog.Logger, inter domain.CartInter) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, exist := lib.ParsIdFromContext(c)
		if exist != "" {
			c.JSON(http.StatusOK, ResponseRemove{Status: "Error", Error: exist})
			return
		}
		err := inter.RemoveCart(c, id)
		if err != nil {
			log.Error("RemoveCart", err.Error())
			c.JSON(http.StatusNotFound, ResponseRemove{Status: "error", Error: "server error"})
			return
		}
		c.JSON(http.StatusOK, ResponseRemove{Status: "OK"})
		return
	}
}

type ResponseGet struct {
	Status string            `json:"status"`
	Error  string            `json:"error,omitempty"`
	Cart   []domain.CartItem `json:"cart"`
}

func GetCart(log *slog.Logger, inter domain.CartInter) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, exist := lib.ParsIdFromContext(c)
		if exist != "" {
			c.JSON(http.StatusOK, ResponseGet{Status: "Error", Error: exist})
			return
		}
		var cartItems []domain.CartItem
		cartItems, err := inter.GetCart(c, id)
		if err != nil {
			log.Error("GetCart", err.Error())
			c.JSON(http.StatusNotFound, ResponseGet{Status: "error", Error: "server error"})
			return
		}
		c.JSON(http.StatusOK, ResponseGet{Status: "OK", Cart: cartItems})
		return
	}
}

type RequestPut struct {
	ProductId int64 `json:"productId" binding:"required"`
	Quantity  int64 `json:"quantity" binding:"required"`
}
type ResponsePut struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

func PutCart(log *slog.Logger, inter domain.CartInter) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, exist := lib.ParsIdFromContext(c)
		if exist != "" {
			c.JSON(http.StatusNotFound, ResponsePut{Status: "Error", Error: exist})
			return
		}
		var req RequestPut
		err := c.ShouldBindJSON(&req)
		if err != nil {
			log.Error("PutCart", err.Error())
			c.JSON(http.StatusBadRequest, ResponsePut{Status: "error", Error: "bad request"})
			return
		}
		err = inter.SetQuantity(c, id, req.ProductId, req.Quantity)
		if err != nil {
			log.Error("PutCart2", err.Error())
			c.JSON(http.StatusNotFound, ResponsePut{Status: "error", Error: "server error"})
			return
		}
		c.JSON(http.StatusOK, ResponsePut{Status: "OK"})
		return
	}
}

type RequestDelete struct {
	ProductId int64 `json:"productId" binding:"required"`
}
type ResponseRemoveById struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

func RemoveById(log *slog.Logger, inter domain.CartInter) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, exist := lib.ParsIdFromContext(c)
		if exist != "" {
			c.JSON(http.StatusNotFound, ResponseRemoveById{Status: "Error", Error: exist})
			return
		}
		err := inter.RemoveByProductId(c, id)
		if err != nil {
			log.Error("RemoveById", err.Error())
			c.JSON(http.StatusNotFound, ResponseRemoveById{Status: "error", Error: "server error"})
			return
		}
		c.JSON(http.StatusOK, ResponseRemoveById{Status: "OK"})
		return
	}
}
