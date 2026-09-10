package services

import "time"

type IdentityClient interface {
    GetContext(token string) (*IdentityContext, error)
}

type PricingClient interface {
    Calculate(req PricingRequest, token string) (PricingResponse, error)
}

type IdentityContext struct {
    RegionCode      string  `json:"region_code"`
    CustomerSegment string  `json:"customer_segment"`
    Currency        string  `json:"currency_code"`  // As per ISO 4217
}

type PricingRequest struct {
    SkuCode        string
    Quantity       int
    RegionCode     string
    CustomerSegment string
    TargetCurrency string
}

// PricingResponse mirrors your pricing microservice contract
type PricingResponse struct {
    OriginalPrice float64   `json:"original_price"`
    FinalPrice    float64   `json:"final_price"`
    CurrencyCode  string    `json:"currency_code"`
    AppliedRules  []uint    `json:"applied_rules"`
    CalculatedAt  time.Time `json:"calculated_at"`
}
