package main

import (
	"amazon/internal/config"
	"amazon/internal/http/handles/auth"
	"amazon/internal/http/handles/cart"
	"amazon/internal/http/handles/checkout"
	"amazon/internal/http/handles/me"
	"amazon/internal/http/handles/products"
	"amazon/internal/http/middleware"
	storage2 "amazon/internal/storage"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {

	cfg := config.MustLoad()

	log := setupLogger()

	storage, err := storage2.New(cfg.StoragePath)
	if err != nil {
		log.Error("Falid db", err)
		os.Exit(1)
	}

	r := gin.Default()

	r.POST("/register", auth.Register(log, storage))
	r.POST("/login", auth.Login(log, storage))
	r.GET("/products", products.GetProducts(log, storage))
	r.GET("/products/:id", products.GetProductById(log, storage))

	api := r.Group("/", middleware.AuthMiddleware(log))
	api.GET("/me", me.MeHandler(log, storage))
	api.GET("/admin", middleware.RequireRole("admin"))
	api.POST("/cart", cart.AddToCart(log, storage))        //добавить в корзину
	api.DELETE("/cart", cart.RemoveCart(log, storage))     //удалить корзину
	api.GET("/cart", cart.GetCart(log, storage))           //получить корзину
	api.PUT("/cart", cart.PutCart(log, storage))           //редактировать корзину
	api.POST("/cartdelet", cart.RemoveById(log, storage))  //удалить из корзины по productsId
	api.POST("/checkout", checkout.Checkout(log, storage)) //оформить заказ

	admin := r.Group("/admin", middleware.RequireRole("admin"), middleware.AuthMiddleware(log))
	admin.POST("/products", products.SaveProduct(log, storage))

	r.Run()
}

func setupLogger() *slog.Logger {
	var log *slog.Logger
	log = slog.New(
		slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
	)
	return log
}
