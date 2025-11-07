package router

import (
	"amazon/internal/http/handles/auth"
	"amazon/internal/http/handles/cart"
	"amazon/internal/http/handles/checkout"
	"amazon/internal/http/handles/me"
	"amazon/internal/http/handles/products"
	"amazon/internal/http/middleware"
	"amazon/internal/storage"
	"log/slog"

	"github.com/gin-gonic/gin"
)

func Router(log *slog.Logger, storage *storage.Storage) *gin.Engine {

	r := gin.Default()

	r.POST("/register", auth.Register(log, storage))
	r.POST("/login", auth.Login(log, storage))
	r.GET("/products", products.GetProducts(log, storage))
	r.GET("/products/:id", products.GetProductById(log, storage))

	api := r.Group("/", middleware.AuthMiddleware(log))
	api.GET("/me", me.MeHandler(log, storage))
	api.POST("/cart", cart.AddToCart(log, storage))         //добавить в корзину
	api.DELETE("/cart", cart.RemoveCart(log, storage))      //удалить корзину
	api.GET("/cart", cart.GetCart(log, storage))            //получить корзину
	api.PUT("/cart", cart.PutCart(log, storage))            //редактировать корзину
	api.POST("/cart/delete", cart.RemoveById(log, storage)) //удалить из корзины по productsId
	api.POST("/checkout", checkout.Checkout(log, storage))  //оформить заказ

	admin := r.Group("/admin", middleware.AuthMiddleware(log), middleware.RequireRole("admin"))
	admin.POST("/products", products.SaveProduct(log, storage))

	return r
}
