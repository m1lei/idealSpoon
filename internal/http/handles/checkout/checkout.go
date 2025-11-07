package checkout

import (
	"amazon/internal/domain"
	"amazon/internal/lib"
	"amazon/internal/service"

	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ResponseError struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

type ResponseCheckout struct {
	Status string           `json:"status"`
	Order  domain.OrderLine `json:"order"`
}

// Checkout godoc
// @Summary      Оформление заказа
// @Description  Оформление заказа пользоваетля(id пользователя берется из JWT token) на основе его коризны, атомарно, после корзина очищается
// @Tags         Checkout
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200    {object}  ResponseCheckout
// @Failure      401    {object}  ResponseError  "неавторизован"
// @Failure      400    {object}  ResponseError  "ошибка в транкзации"
// @Router       /Checkout [post]
func Checkout(log *slog.Logger, inter domain.CheckoutInter) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, exists := lib.ParsIdFromContext(c)
		if exists != "" {
			log.Error("checkout:28", exists)
			c.JSON(http.StatusUnauthorized, ResponseError{Status: "error", Error: exists})
			return
		}
		var msg domain.OrderLine

		msg, err := service.Checkout(log, c, id, inter)
		if err != nil {
			log.Error("checkout:line34", err.Error())
			c.JSON(http.StatusBadRequest, ResponseError{Status: "error", Error: err.Error()})
			return
		}
		c.JSON(http.StatusOK, ResponseCheckout{Status: "ok", Order: msg})
		return
	}
}
