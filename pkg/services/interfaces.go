package services

import (
    "context"

    "github.com/slaghuis/YC-Cart/pkg/models"
)

// BasketService defines basket operations
type BasketService interface {
    GetBasket(ctx context.Context, customerID string) (*models.Basket, error)
    AddItem(ctx context.Context, customerID string, sku string, qty int) (*models.BasketItem, error)
    UpdateItem(ctx context.Context, itemID string, qty int) error
    RemoveItem(ctx context.Context, itemID string) error
    ClearBasket(ctx context.Context, customerID string) error
    PriceBasket(ctx context.Context, customerID string, token string) ([]PricingResponse, error)
}

// WishlistService defines wishlist operations
type WishlistService interface {
    ListWishlists(ctx context.Context, customerID string) ([]models.Wishlist, error)
    CreateWishlist(ctx context.Context, customerID, name string) (*models.Wishlist, error)
    GetWishlist(ctx context.Context, wishlistID string) (*models.Wishlist, error)
    UpdateWishlist(ctx context.Context, wishlistID, name string) error
    DeleteWishlist(ctx context.Context, wishlistID string) error
    AddItem(ctx context.Context, wishlistID, sku string, qty int) (*models.WishlistItem, error)
    UpdateItem(ctx context.Context, itemID string, qty int) error
    RemoveItem(ctx context.Context, itemID string) error
}
