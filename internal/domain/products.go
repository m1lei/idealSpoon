package domain

//implementation DTO
import (
	"context"
	"time"
)

// структура которая приходит из бд Products
type ProductDb struct {
	Id          int64
	Articul     string
	Name        string
	Description string
	Price       int64
	Stock       int64
	IsActive    bool
	CreatedAt   time.Time
}

// структура для сохранения в бд
type ProductSave struct {
	Articul     string
	Name        string
	Description string
	Price       int64
	Stock       int64
}

// структура для тела query запроса
type ProductQuery struct {
	Name     string `form:"name"`
	MinPrice int64  `form:"min_price"`
	MaxPrice int64  `form:"max_price"`
}

type ProdInter interface {
	GetProductsAll(ctx context.Context, f ProductQuery) ([]ProductDb, error)
	SaveProduct(p ProductSave) error
	GetProductByID(ctx context.Context, id int64) (ProductDb, error)
}
