package products

import (
	"amazon/internal/domain"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Status   string             `json:"status"`
	Products []domain.ProductDb `json:"products,omitempty"`
	Error    string             `json:"error,omitempty"`
}
type ProductQuery struct {
	Name     string `form:"name"`
	MinPrice int64  `form:"min_price"`
	MaxPrice int64  `form:"max_price"`
}

func GetProducts(log *slog.Logger, prod domain.ProdInter) gin.HandlerFunc {
	return func(c *gin.Context) {
		var filter ProductQuery

		if err := c.ShouldBindQuery(&filter); err != nil {
			c.JSON(http.StatusBadRequest, Response{Status: "error", Error: err.Error()})
			return
		}

		products, err := prod.GetProductsAll(c, domain.ProductQuery{
			Name:     filter.Name,
			MinPrice: filter.MinPrice,
			MaxPrice: filter.MaxPrice,
		})
		if err != nil {
			log.Error(err.Error())
			c.JSON(http.StatusInternalServerError, Response{Status: "error", Error: "Error fetching products"})
			return
		}
		if products == nil {
			c.JSON(http.StatusOK, Response{Status: "Ok", Error: "Products not found"})
			return
		}
		c.JSON(http.StatusOK, Response{Status: "OK", Products: products})
		return
	}
}

type RequestSave struct {
	Articul     string `json:"articul" binding:"required"`
	Name        string `json:"name" binding:"required,max=200"`
	Description string `json:"description" binding:"required,max=400"`
	Price       int    `json:"price" binding:"required,min=0"`
	Stock       int    `json:"stock" binding:"required,min=0"`
}
type ResponseSave struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
	Data   string `json:"data,omitempty"`
}

// TODO: make функция парсер ошибок валидатора для отправки обратно в клиент
func SaveProduct(log *slog.Logger, prod domain.ProdInter) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RequestSave
		if err := c.ShouldBindJSON(&req); err != nil {
			log.Error(err.Error())
			c.JSON(http.StatusBadRequest, ResponseSave{Status: "error", Error: "bad request"})
			return
		}

		in := domain.ProductSave{
			Articul:     req.Articul,
			Name:        req.Name,
			Description: req.Description,
			Price:       int64(req.Price),
			Stock:       int64(req.Stock),
		}
		err := prod.SaveProduct(in)
		if err != nil {
			log.Error("products/products.go:56", err.Error())
			c.JSON(http.StatusInternalServerError, ResponseSave{Status: "error", Error: "Fail save product"})
			return
		}
		log.Info("Products saved")
		c.JSON(http.StatusCreated, ResponseSave{Status: "OK", Data: "Product saved"})
	}
}

type ResponseById struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

func GetProductById(log *slog.Logger, prod domain.ProdInter) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")

		userId, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			log.Error(err.Error())
			c.JSON(http.StatusBadRequest, ResponseSave{Status: "error", Error: "bad id products/ Products NOT Found"})
			return
		}
		var p domain.ProductDb

		p, err = prod.GetProductByID(c, userId)

		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusNotFound, ResponseById{Status: "error", Error: "Product not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, ResponseById{Status: "error", Error: "Server Error"})
			return
		}
		log.Debug("Product found", p)
		c.JSON(http.StatusOK, gin.H{"Status": "OK", "Product": p})
		return
	}
}
