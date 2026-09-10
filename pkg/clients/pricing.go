package clients

import (
  "github.com/slaghuis/YC-Cart/pkg/api"
  "github.com/slaghuis/YC-Cart/pkg/services"
)


type pricingClient struct {
    apiServer *api.APIServer
}

func NewPricingClient(apiServer *api.APIServer) services.PricingClient {
    return &pricingClient{apiServer: apiServer}
}

func (c *pricingClient) Calculate(req services.PricingRequest, token string) (services.PricingResponse, error) {
    var out services.PricingResponse
    err := c.apiServer.APICall("POST",
        "/internal/pricing/calculate",
        token,
        req,   // request body
        &out,  // response body
    )
    if err != nil {
        return services.PricingResponse{}, err
    }
    return out, nil
}
