package services

import (
    "context"
    "time"

    "github.com/google/uuid"

    "github.com/slaghuis/YC-Cart/pkg/models"
    "github.com/slaghuis/YC-Cart/pkg/repositories"
    "github.com/slaghuis/YC-Cart/pkg/utils"
)

type basketService struct {
    repo           *repositories.BasketRepository
    cacheRepo      *repositories.PriceCacheRepository
    identityClient IdentityClient
    pricingClient  PricingClient
}

func NewBasketService(repo *repositories.BasketRepository,
    cacheRepo      *repositories.PriceCacheRepository,
    identity IdentityClient,
    pricing PricingClient) BasketService {
    return &basketService{repo: repo, cacheRepo: cacheRepo, identityClient: identity, pricingClient: pricing}
}

func (s *basketService) GetBasket(ctx context.Context, customerID string) (*models.Basket, error) {
    return s.repo.FindByCustomerID(customerID)
}

func (s *basketService) AddItem(ctx context.Context, customerID string, sku string, qty int) (*models.BasketItem, error) {
    // Ensure customer exists
    _, err := s.repo.FindOrCreateCustomer(customerID)
    if err != nil {
        return nil, err
    }

    // Ensure basket exists
    basket, err := s.repo.FindOrCreateBasket(customerID)
    if err != nil {
        return nil, err
    }

    // Check if item already exists in basket
    existingItem, err := s.repo.FindBasketItem(basket.BasketID, sku)
    if err == nil && existingItem != nil {
        // Item exists → update quantity
        existingItem.Quantity += qty
        existingItem.AddedAt = time.Now()
        err = s.repo.SaveItem(existingItem)
        return existingItem, err
    }

    // Item not found → create new
    item := &models.BasketItem{
        BasketID: basket.BasketID,
        SkuCode:  sku,
        Quantity: qty,
        AddedAt:  time.Now(),
    }
    err = s.repo.SaveItem(item)
    return item, err
}

func (s *basketService) UpdateItem(ctx context.Context, itemID string, qty int) error {
  item, err := s.repo.FindByItemID(itemID)
  if err != nil {
      return err
  }
  item.Quantity = qty
  err = s.repo.SaveItem(item)
  return err
}

func (s *basketService) RemoveItem(ctx context.Context, itemID string) error {
  err := s.repo.DeleteByItemID(itemID)
  return err
}

func (s *basketService) ClearBasket(ctx context.Context, customerID string) error {
  basket, err := s.repo.FindByCustomerID(customerID)
  if err != nil {
      return err
  }
  err = s.repo.DeleteByBasketID(basket.BasketID)
  return err
}

func (s *basketService) PriceBasket(ctx context.Context, customerID string, token string) ([]PricingResponse, error) {
    basket, err := s.repo.FindByCustomerID(customerID)
    if err != nil {
        return nil, err
    }

    identity, err := s.identityClient.GetContext(token)
    if err != nil {
        return nil, err
    }

    var responses []PricingResponse
    for _, item := range basket.Items {
        // Check cache first
        cached, _ := s.cacheRepo.FindValidPrice(item.SkuCode, identity.RegionCode, identity.CustomerSegment, identity.Currency)
        if cached != nil {
            responses = append(responses, PricingResponse{
                OriginalPrice: cached.OriginalPrice,
                FinalPrice:    cached.FinalPrice,
                CurrencyCode:  cached.CurrencyCode,
                AppliedRules: utils.ParseRules(cached.AppliedRules),
                CalculatedAt:  cached.CachedAt,
            })
            continue
        }

        // Call pricing service if not cached
        req := PricingRequest{
            SkuCode:        item.SkuCode,
            Quantity:       item.Quantity,
            RegionCode:     identity.RegionCode,
            CustomerSegment: identity.CustomerSegment,
            TargetCurrency: identity.Currency,
        }
        resp, err := s.pricingClient.Calculate(req, token)
        if err != nil {
            return nil, err
        }

        // Save to cache
        s.cacheRepo.SavePrice(&models.PriceCache{
            CacheID:        uuid.NewString(),
            SkuCode:        item.SkuCode,
            RegionCode:     identity.RegionCode,
            CustomerSegment: identity.CustomerSegment,
            CurrencyCode:   identity.Currency,
            OriginalPrice:  resp.OriginalPrice,
            FinalPrice:     resp.FinalPrice,
            AppliedRules:   utils.SerializeRules(resp.AppliedRules),
            CachedAt:       time.Now(),
            ExpiresAt:      time.Now().Add(15 * time.Minute),
        })

        responses = append(responses, resp)
    }
    return responses, nil
}

/*
func (s *basketService) PriceBasket(ctx context.Context, customerID string, token string) ([]PricingResponse, error) {
    basket, err := s.repo.FindByCustomerID(customerID)
    if err != nil {
        return nil, err
    }

    identity, err := s.identityClient.GetContext(token)
    if err != nil {
        return nil, err
    }

    var responses []PricingResponse
    for _, item := range basket.Items {
        req := PricingRequest{
            SkuCode:        item.SkuCode,
            Quantity:       item.Quantity,
            RegionCode:     identity.RegionCode,
            CustomerSegment: identity.CustomerSegment,
            TargetCurrency: identity.Currency,
        }
        resp, err := s.pricingClient.Calculate(req, token)
        if err != nil {
            return nil, err
        }
        responses = append(responses, resp)
    }
    return responses, nil
}
*/
