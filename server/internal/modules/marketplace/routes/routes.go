package routes

import (
	"quester/internal/modules/marketplace/controllers"

	"github.com/gofiber/fiber/v2"
)

// Register registers all marketplace module routes
func Register(
	app *fiber.App,
	authMiddleware fiber.Handler,
	productController *controllers.ProductController,
	cartController *controllers.CartController,
	orderController *controllers.OrderController,
	listingController *controllers.ListingController,
) {
	marketplace := app.Group("/api/v1/marketplace")

	// ========================================
	// Products
	// ========================================
	products := marketplace.Group("/products", authMiddleware)
	products.Get("/", productController.List)
	products.Get("/search", productController.Search)
	products.Post("/", productController.Create)
	products.Get("/:id", productController.GetByID)
	products.Put("/:id", productController.Update)
	products.Delete("/:id", productController.Delete)

	// ========================================
	// Cart
	// ========================================
	cart := marketplace.Group("/cart", authMiddleware)
	cart.Get("/", cartController.GetCart)
	cart.Post("/items", cartController.AddItem)
	cart.Put("/items/:productId", cartController.UpdateItemQuantity)
	cart.Delete("/items/:productId", cartController.RemoveItem)
	cart.Delete("/", cartController.ClearCart)

	// ========================================
	// Orders
	// ========================================
	orders := marketplace.Group("/orders", authMiddleware)
	orders.Post("/", orderController.CreateFromCart)
	orders.Get("/", orderController.ListBuyerOrders)
	orders.Get("/seller", orderController.ListSellerOrders)
	orders.Get("/:id", orderController.GetByID)
	orders.Put("/:id/status", orderController.UpdateStatus)

	// ========================================
	// Listings (Classifieds/Property)
	// ========================================
	listings := marketplace.Group("/listings", authMiddleware)
	listings.Get("/", listingController.List)
	listings.Post("/nearby", listingController.SearchNearby)
	listings.Post("/", listingController.Create)
	listings.Get("/:id", listingController.GetByID)
	listings.Put("/:id", listingController.Update)
	listings.Delete("/:id", listingController.Delete)
}
