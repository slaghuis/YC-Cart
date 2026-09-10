package handler
/* ************************************************************************************
 * Usage Flow
 * ************************************************************************************ */

import (
  "net/http"
  "github.com/gin-gonic/gin"
)

// Handler for r.GET("/basket", h.GetBasket)
func (h *Handler) GetBasket(c *gin.Context) {
    customerID := c.GetString("user_id")

    basket, err := h.BasketService.GetBasket(c.Request.Context(), customerID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, basket)
}

// Handler for r.POST("/basket/items", h.AddBasketItem)
func (h *Handler) AddBasketItem(c *gin.Context) {
  customerID := c.GetString("user_id")

  var input struct {
    SKUCode        string `json:"sku_code" binding:"required"`
    Quantity       int    `json:"quantity"`
  }

  if err := c.ShouldBindJSON(&input); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{
      "status": "error",
      "message": "bad request: " + err.Error(),
    })
    return
  }

  basketItem, err := h.BasketService.AddItem(c.Request.Context(), customerID, input.SKUCode, input.Quantity)
  if err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
      return
  }

  c.JSON(http.StatusCreated, basketItem)
}

// r.PUT("/basket/items/:id", h.UpdateBasketItem)
func (h *Handler) UpdateBasketItem(c *gin.Context) {
  id := c.Param("id")

  var input struct {
    Quantity       int    `json:"quantity" binding:"required"`
  }

  if err := c.ShouldBindJSON(&input); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{
      "status": "error",
      "message": "bad request: " + err.Error(),
    })
    return
  }

  err := h.BasketService.UpdateItem(c.Request.Context(), id, input.Quantity)
  if err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
      return
  }

  c.JSON(http.StatusOK, gin.H{"status": "basket item updated"})
}

// r.DELETE("/basket/items/:id", h.DeleteBasketItem)
func (h *Handler) DeleteBasketItem(c *gin.Context) {
  id := c.Param("id")

  err := h.BasketService.RemoveItem(c.Request.Context(), id)
  if err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
      return
  }

  c.JSON(http.StatusOK, gin.H{"status": "basket item deleted"})
}

// r.DELETE("/basket", h.ClearBasket)
func (h *Handler) ClearBasket(c *gin.Context) {
  customerID := c.GetString("user_id")
  err := h.BasketService.ClearBasket(c.Request.Context(), customerID)
  if err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
      return
  }

  c.JSON(http.StatusOK, gin.H{"status": "basket cleared"})
}

func (h *Handler) PriceBasket(c *gin.Context) {
    customerID := c.GetString("user_id")
    token := c.GetString("token_key")

    pricing, err := h.BasketService.PriceBasket(c.Request.Context(), customerID, token)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, pricing)
}
