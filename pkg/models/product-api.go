package models

/* These are structures that we expect to receive from other API's */

type VariantResponse struct {
    Name    string           `json:"name"`
    Options []OptionResponse `json:"options"`
}

type OptionResponse struct {
    OptionID   uint   `json:"option_id"`
    OptionName string `json:"option_name"`
    Selected   bool   `json:"selected"`
}

type SKUProductResponse struct {
  ID           uint               `json:"id"`
  Name         string             `json:"name"`
  Variants     []VariantResponse  `json:"variants"`
}
