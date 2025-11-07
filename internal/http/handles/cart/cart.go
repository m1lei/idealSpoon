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

// AddToCart godoc
// @Summary      Добавить товар в корзину
// @Description  Добавляет товар в корзину по его ID. Можно редактировать количество.
// @Tags         cart
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        input  body      RequestAdd  true  "Параметры добавления товара в корзину"
// @Success      200    {object}  ResponseAdd
// @Failure      400    {object}  ResponseAdd  "Неверный запрос"
// @Failure      404    {object}  ResponseAdd  "Товар не найден"
// @Failure      500    {object}  ResponseAdd  "Внутренняя ошибка сервера"
// @Router       /cart [post]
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

// RemoveCart godoc
// @Summary удаляет корзину пользоавтеля
// @Description очищает коризну пользователя
// @Tags cart
// @Produce json
// @Accept json
// @Security     BearerAuth
// @Success 200 {object} ResponseRemove
// @Failure 404 {object} ResponseRemove
// @Failure 401 {object} ResponseRemove
// @Router       /cart [delete]
func RemoveCart(log *slog.Logger, inter domain.CartInter) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, exist := lib.ParsIdFromContext(c)
		if exist != "" {
			c.JSON(http.StatusUnauthorized, ResponseRemove{Status: "Error", Error: exist})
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

type ResponseGetErr struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}
type ResponseGet struct {
	Status string            `json:"status"`
	Cart   []domain.CartItem `json:"cart"`
}

// GetCart godoc
// @Summary получить корзину
// @Description получает коризну пользователя
// @Tags cart
// @Produce json
// @Accept json
// @Security BearyAuth
// @Success 200 {object} ResponseGet
// @Failure 404 {object} ResponseGetErr
// @Failure 401 {object} ResponseGetErr
// @Router       /cart [get]
func GetCart(log *slog.Logger, inter domain.CartInter) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, exist := lib.ParsIdFromContext(c)
		if exist != "" {
			c.JSON(http.StatusUnauthorized, ResponseGetErr{Status: "Error", Error: exist})
			return
		}
		var cartItems []domain.CartItem
		cartItems, err := inter.GetCart(c, id)
		if err != nil {
			log.Error("GetCart", err.Error())
			c.JSON(http.StatusNotFound, ResponseGetErr{Status: "error", Error: "server error"})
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

// PutCart godoc
// @Summary редактировать кол-во товара в корзине
// @Description по id вписывает новое количество товара в коризну
// @Tags cart
// @Produce json
// @Accept json
// @Param input body RequestPut true "Параметры редактирование кол-во товара в корзине обезательны"
// @Security BearyAuth
// @Success 200 {object} ResponsePut
// @Failure 401 {object} ResponsePut
// @Failure 404 {object} ResponsePut
// @Router       /cart [put]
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

// RemoveById godoc
// @Summary remove from cart Product by Id
// @Description по id удаляет товар из коризны
// @Tags cart
// @Produce json
// @Accept json
// @Param input  body      RequestDelete  true  "Параметр id товара которого нужно удалить"
// @Security BearyAuth
// @Success 200 {object} ResponseRemoveById
// @Failure 404 {object} ResponseRemoveById
// @Router       /cart/delete [post]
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
