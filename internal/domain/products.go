package domain

//implementation DTO
import "time"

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
type ProdInter interface {
	GetProductsAll() ([]ProductDb, error)
	SaveProduct(p ProductSave) error
}
