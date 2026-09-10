package router

import (
  "net/http"
  "github.com/gin-gonic/gin"
	"github.com/slaghuis/YC-Cart/pkg/handler"
  "github.com/slaghuis/YC-Cart/pkg/config"
  "github.com/slaghuis/YC-Cart/pkg/middleware"
)

func NewRouter(h *handler.Handler, cfg config.JwtConfigurations) *gin.Engine {
    r := gin.Default()

    // Health
    r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

    v1 := r.Group("/api/v1")

    // Example protected route for your own testing
    auth := v1.Group("/")
    auth.Use(middleware.RequireAccessToken(cfg))

//    auth.GET("/:id/items", h.ListItems)
//    auth.POST("/:id/items", h.AddItem)

    // Basket
    auth.GET("/items", h.GetBasket)
    auth.POST("/items", h.AddBasketItem)
    auth.PUT("/items/:id", h.UpdateBasketItem)
    auth.DELETE("/items/:id", h.DeleteBasketItem)
    auth.DELETE("/items", h.ClearBasket)

    // Wishlists
    auth.GET("/wishlists", h.ListWishlists)
    auth.POST("/wishlists", h.CreateWishlist)
    auth.GET("/wishlists/:id", h.GetWishlist)
    auth.PUT("/wishlists/:id", h.UpdateWishlist)
    auth.DELETE("/wishlists/:id", h.DeleteWishlist)

    // Wishlist Items
    auth.POST("/wishlists/:id/items", h.AddWishlistItem)
    auth.PUT("/wishlists/:id/items/:item_id", h.UpdateWishlistItem)
    auth.DELETE("/wishlists/:id/items/:item_id", h.DeleteWishlistItem)

    // Pricing integration
    auth.POST("/price", h.PriceBasket)

    return r
}
