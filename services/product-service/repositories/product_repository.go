package repositories

import (
	"context"

	"github.com/AfshinNajafi74/gocommerce/services/product-service/models"
	"gorm.io/gorm"
)

type ProductRepository struct {
	DB *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{
		DB: db,
	}
}

// Get all products
func (r *ProductRepository) FindAll(
	ctx context.Context,
) ([]models.Product, error) {

	var products []models.Product

	err := r.DB.WithContext(ctx).
		Order("id DESC").
		Find(&products).Error

	return products, err
}

// Get product by ID
func (r *ProductRepository) FindByID(
	ctx context.Context,
	id uint,
) (models.Product, error) {

	var product models.Product

	err := r.DB.WithContext(ctx).
		First(&product, id).Error

	return product, err
}

// Create product
func (r *ProductRepository) Create(
	ctx context.Context,
	product *models.Product,
) error {

	return r.DB.WithContext(ctx).
		Create(product).Error
}
