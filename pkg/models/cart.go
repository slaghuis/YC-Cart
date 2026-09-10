package models

import (
  "gorm.io/gorm"
  "time"

  "github.com/google/uuid"
)

type Customer struct {
    CustomerID        string         `gorm:"type:uuid;primaryKey"`
    ExternalIdentityID string        `gorm:"uniqueIndex"`
    CreatedAt         time.Time
    UpdatedAt         time.Time
    Wishlists         []Wishlist     `gorm:"foreignKey:CustomerID;constraint:OnDelete:CASCADE;"`
    Basket            Basket         `gorm:"foreignKey:CustomerID;constraint:OnDelete:CASCADE;"`
}

type Wishlist struct {
    WishlistID string    `gorm:"type:uuid;primaryKey"`
    CustomerID string    `gorm:"type:uuid;index"`
    Name       string
    CreatedAt  time.Time
    UpdatedAt  time.Time
    Items      []WishlistItem  `gorm:"foreignKey:WishlistID;constraint:OnDelete:CASCADE;"`
}

func (b *Wishlist) BeforeCreate(tx *gorm.DB) (err error) {
    if b.WishlistID == "" {
        b.WishlistID = uuid.NewString()
    }
    return
}

type WishlistItem struct {
    WishlistItemID string    `gorm:"type:uuid;primaryKey"`
    WishlistID     string    `gorm:"type:uuid;index:idx_wishlist_sku,unique"`
    SkuCode        string    `gorm:"index:idx_wishlist_sku,unique"`
    Quantity       int
    AddedAt        time.Time
}


func (b *WishlistItem) BeforeCreate(tx *gorm.DB) (err error) {
    if b.WishlistItemID == "" {
        b.WishlistItemID = uuid.NewString()
    }
    return
}


type Basket struct {
    BasketID   string    `gorm:"type:uuid;primaryKey"`
    CustomerID string    `gorm:"type:uuid;uniqueIndex"`
    CreatedAt  time.Time
    UpdatedAt  time.Time
    Items      []BasketItem    `gorm:"foreignKey:BasketID;constraint:OnDelete:CASCADE;"`
}

func (b *Basket) BeforeCreate(tx *gorm.DB) (err error) {
    if b.BasketID == "" {
        b.BasketID = uuid.NewString()
    }
    return
}

type BasketItem struct {
    BasketItemID string    `gorm:"type:uuid;primaryKey"`
    BasketID     string    `gorm:"type:uuid;index:idx_basket_sku,unique"`
    SkuCode      string    `gorm:"index:idx_basket_sku,unique"`
    Quantity     int
    AddedAt      time.Time
}

func (b *BasketItem) BeforeCreate(tx *gorm.DB) (err error) {
    if b.BasketItemID == "" {
        b.BasketItemID = uuid.NewString()
    }
    return
}

// Composite unique index
func (BasketItem) TableName() string {
    return "basket_items"
}
