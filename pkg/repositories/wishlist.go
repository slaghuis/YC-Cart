package repositories

import (
    "gorm.io/gorm"
    "github.com/slaghuis/YC-Cart/pkg/models"
)

type WishlistRepository struct {
    db *gorm.DB
}

func NewWishlistRepository(db *gorm.DB) *WishlistRepository {
    return &WishlistRepository{db: db}
}

func (r *WishlistRepository) ListByCustomerID(customerID string) ([]models.Wishlist, error) {
  var list []models.Wishlist
  err := r.db.Where("customer_id = ?", customerID).Find(&list).Error
  return list, err
}

func (r *WishlistRepository) FindWishlistByID(wishlistID string) (*models.Wishlist, error) {
  var wishlist models.Wishlist
  err := r.db.First(&wishlist, "wishlist_id = ?", wishlistID).Error
  return &wishlist, err
}

func (r *WishlistRepository) SaveWishlist(wishlist *models.Wishlist) error {
  return r.db.Save(wishlist).Error
}

func (r *WishlistRepository) DeleteByWishlistID(wishlistID string) (error) {
  return r.db.Where("wishlist_id = ?", wishlistID).Delete(&models.Wishlist{}).Error
}

func (r *WishlistRepository) FindWishlistItem(wishlistID string, sku string) (*models.WishlistItem, error) {
    var item models.WishlistItem
    err := r.db.Where("wishlist_id = ? AND sku_code = ?", wishlistID, sku).First(&item).Error
    if err != nil {
        return nil, err
    }
    return &item, nil
}

func (r *WishlistRepository) SaveItem(item *models.WishlistItem) error {
    return r.db.Save(item).Error
}

/*
func (r *WishlistRepository) SaveWishlistItem(wishlistitem *models.WishlistItem) error {
  return r.db.Save(wishlistitem).Error
}
*/

func (r *WishlistRepository) FindByWishlistItemID(wishlistItemID string) (*models.WishlistItem, error) {
  var item models.WishlistItem
  err := r.db.First(&item, "wishlist_item_id = ?", wishlistItemID).Error
  return &item, err
}

func (r *WishlistRepository) DeleteByWishlistItemID(wishlistItemID string) error {
  return r.db.Where("wishlist_item_id = ?", wishlistItemID).Delete(&models.WishlistItem{}).Error
}
