package handler

import (
  "net/http"
  "github.com/gin-gonic/gin"
)

// r.GET("/wishlists", h.ListWishlists)
func (h *Handler) ListWishlists(c *gin.Context) {
  c.JSON(http.StatusCreated, gin.H{"status": "wishlists"})
}

// r.POST("/wishlists", h.CreateWishlist)
func (h *Handler) CreateWishlist(c *gin.Context) {
    // Bind JSON, insert into BasketItems
    c.JSON(http.StatusCreated, gin.H{"status": "wishlist created"})
}

// r.GET("/wishlists/:id", h.GetWishlist)
func (h *Handler) GetWishlist(c *gin.Context) {
  c.JSON(http.StatusCreated, gin.H{"status": "wishlist attached"})
}

// r.PUT("/wishlists/:id", h.UpdateWishlist)
func (h *Handler) UpdateWishlist(c *gin.Context) {
  c.JSON(http.StatusCreated, gin.H{"status": "wishlist updated"})
}

//r.DELETE("/wishlists/:id", h.DeleteWishlist)
func (h *Handler) DeleteWishlist(c *gin.Context) {
  c.JSON(http.StatusCreated, gin.H{"status": "wishlist deleted"})
}
