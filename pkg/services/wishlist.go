package services

import (
    "context"
    "github.com/slaghuis/YC-Cart/pkg/models"
    "github.com/slaghuis/YC-Cart/pkg/repositories"
    "time"
)

type wishlistService struct {
    repo           *repositories.WishlistRepository
    identityClient IdentityClient
    pricingClient  PricingClient
}

func NewWishlistService(repo *repositories.WishlistRepository,
    identity IdentityClient,
    pricing PricingClient) WishlistService {
    return &wishlistService{repo: repo, identityClient: identity, pricingClient: pricing}
}

func (s *wishlistService) ListWishlists(ctx context.Context, customerID string) ([]models.Wishlist, error) {
    return s.repo.ListByCustomerID(customerID)
}

func (s *wishlistService) CreateWishlist(ctx context.Context, customerID, name string) (*models.Wishlist, error) {
  wishlist := &models.Wishlist{CustomerID: customerID, Name: name}
  err := s.repo.SaveWishlist(wishlist)
  return wishlist, err
}

func (s *wishlistService) GetWishlist(ctx context.Context, wishlistID string) (*models.Wishlist, error) {
  return s.repo.FindWishlistByID(wishlistID)
}

func (s *wishlistService) UpdateWishlist(ctx context.Context, wishlistID, name string) (error) {
  wishlist, err := s.repo.FindWishlistByID(wishlistID)
  if err != nil {
      return err
  }
  wishlist.Name = name
  err = s.repo.SaveWishlist(wishlist)
  return err
}

func (s *wishlistService) DeleteWishlist(ctx context.Context, wishlistID string) (error) {
  return s.repo.DeleteByWishlistID(wishlistID)
}


/*func (s *wishlistService) AddItem(ctx context.Context, wishlistID, sku string, qty int) (*models.WishlistItem, error) {
  item := &models.WishlistItem{WishlistID: wishlistID, SkuCode: sku, Quantity: qty}
  err := s.repo.SaveWishlistItem(item)
  return item, err
}
*/

func (s *wishlistService) AddItem(ctx context.Context, wishlistID string, sku string, qty int) (*models.WishlistItem, error) {
    // Ensure wishlist exists
    wishlist, err := s.repo.FindWishlistByID(wishlistID)
    if err != nil {
        return nil, err
    }

    // Check if item already exists
    existingItem, err := s.repo.FindWishlistItem(wishlist.WishlistID, sku)
    if err == nil && existingItem != nil {
        // Merge quantities
        existingItem.Quantity += qty
        existingItem.AddedAt = time.Now()
        err = s.repo.SaveItem(existingItem)
        return existingItem, err
    }

    // Create new item
    item := &models.WishlistItem{
        WishlistID: wishlist.WishlistID,
        SkuCode:    sku,
        Quantity:   qty,
        AddedAt:    time.Now(),
    }
    err = s.repo.SaveItem(item)
    return item, err
}

func (s *wishlistService) UpdateItem(ctx context.Context, itemID string, qty int) error {
  item, err := s.repo.FindByWishlistItemID(itemID)
  if err != nil {
      return err
  }
  item.Quantity = qty
  err = s.repo.SaveItem(item)
  return err

}

func (s *wishlistService) RemoveItem(ctx context.Context, itemID string) error {
  return s.repo.DeleteByWishlistItemID(itemID)
}
