package main

import (
  "log"
  "os"
  "time"
  "github.com/joho/godotenv"
  "github.com/slaghuis/YC-Cart/pkg/api"
  "github.com/slaghuis/YC-Cart/pkg/config"
  "github.com/slaghuis/YC-Cart/pkg/clients"
  "github.com/slaghuis/YC-Cart/pkg/database"
  "github.com/slaghuis/YC-Cart/pkg/gateway"
  "github.com/slaghuis/YC-Cart/pkg/handler"
  "github.com/slaghuis/YC-Cart/pkg/router"
  "github.com/slaghuis/YC-Cart/pkg/repositories"
  "github.com/slaghuis/YC-Cart/pkg/services"
)

var cfg config.Configurations

func init() {
  // Set the file name of the configurations file
  mode := os.Getenv("GIN_MODE")
  if len(mode) == 0 {
    log.Println("GIN_MODE env var not set, assuming development")
    mode = "development"
  }
  log.Printf("Starting Micro Service in %s mode", mode)
}

func main() {
  // Load environment variables from .env file
  err := godotenv.Load()
  if err != nil {
    log.Fatalf("Error loading .env file: %v", err)
  }
  cfg = config.LoadConfig()

  // Define a API object
  api :=  api.NewAPIServer("http://localhost:8080") // URL of the API gateway

  // Initialize Database
  db, err := database.Connect(cfg.Database)
  if err != nil {
    log.Fatal(err)
    panic("Cannot connect to DB")
  }
  if db == nil {
    log.Fatal("Database connection returned nil")
  }

  log.Println("Connected to Database!")

  basketRepo := repositories.NewBasketRepository(db)
  wishlistRepo := repositories.NewWishlistRepository(db)
  cacheRepo := repositories.NewPriceCacheRepository(db)

  identityClient := clients.NewIdentityClient(api)
  pricingClient := clients.NewPricingClient(api)

  basketSvc := services.NewBasketService(basketRepo, cacheRepo, identityClient, pricingClient)
  wishlistSvc := services.NewWishlistService(wishlistRepo, identityClient, pricingClient)

  handler := handler.NewHandler(db, api, basketSvc, wishlistSvc)

  handler.Migrate()


  // Register after a slight delay to ensure server is up
  go func() {
      time.Sleep(2 * time.Second)
      gateway.RegisterWithGateway()
  }()

  router := router.NewRouter(handler, cfg.Security)
  router.Run(":" + cfg.Server.Port)
}
