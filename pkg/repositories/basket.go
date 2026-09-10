package repositories

import (
    "gorm.io/gorm"
    "github.com/slaghuis/YC-Cart/pkg/models"
)

type BasketRepository struct {
    db *gorm.DB
}

func NewBasketRepository(db *gorm.DB) *BasketRepository {
    return &BasketRepository{db: db}
}


func (r *BasketRepository) FindOrCreateCustomer(customerID string) (*models.Customer, error) {
    customer := models.Customer{CustomerID: customerID}
    err := r.db.FirstOrCreate(&customer, models.Customer{CustomerID: customerID}).Error
    return &customer, err
}

func (r *BasketRepository) FindOrCreateBasket(customerID string) (*models.Basket, error) {
    basket := models.Basket{CustomerID: customerID}
    err := r.db.FirstOrCreate(&basket, models.Basket{CustomerID: customerID}).Error
    return &basket, err
}

func (r *BasketRepository) FindByCustomerID(customerID string) (*models.Basket, error) {
    var basket models.Basket
    err := r.db.Preload("Items").Where("customer_id = ?", customerID).First(&basket).Error
    return &basket, err
}


func (r *BasketRepository) SaveItem(item *models.BasketItem) error {
    return r.db.Save(item).Error
}

func (r *BasketRepository) FindByItemID(itemID string) (*models.BasketItem, error) {
  var basketItem models.BasketItem
  err := r.db.First(&basketItem, "item_id = ?", itemID).Error
  return &basketItem, err
}

func (r *BasketRepository) FindBasketItem(basketID string, sku string) (*models.BasketItem, error) {
    var item models.BasketItem
    err := r.db.Where("basket_id = ? AND sku_code = ?", basketID, sku).First(&item).Error
    if err != nil {
        return nil, err
    }
    return &item, nil
}

func (r *BasketRepository) DeleteByItemID(itemID string) (error) {
  err := r.db.Where("item_id = ?", itemID).Delete(&models.BasketItem{}).Error
  return err
}

func (r *BasketRepository) DeleteByBasketID(basketID string) (error) {
  err := r.db.Where("basket_id = ?", basketID).Delete(&models.BasketItem{}).Error
  return err
}
