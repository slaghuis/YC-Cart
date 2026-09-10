package handler

import (
  "net/http"
  "github.com/gin-gonic/gin"
)

//r.POST("/wishlists/:id/items", h.AddWishlistItem)
func (h *Handler) AddWishlistItem(c *gin.Context) {
  c.JSON(http.StatusCreated, gin.H{"status": "wishlist item added"})
}

// r.PUT("/wishlists/:id/items/:item_id", h.UpdateWishlistItem)
func (h *Handler) UpdateWishlistItem(c *gin.Context) {
  c.JSON(http.StatusCreated, gin.H{"status": "wishlist item updated"})
}

//r.DELETE("/wishlists/:id/items/:item_id", h.DeleteWishlistItem)
func (h *Handler) DeleteWishlistItem(c *gin.Context) {
  c.JSON(http.StatusCreated, gin.H{"status": "wishlist item deleted"})
}
