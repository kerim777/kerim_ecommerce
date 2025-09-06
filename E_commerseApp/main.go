package main

import (
	"ecomApp/controllers"
	"ecomApp/initializers"
	"ecomApp/middleware"
	"ecomApp/router"

	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnv()
	initializers.ConnectDB()
}

func main() {
	r := gin.Default()
	r.POST("/register", controllers.RegisterUser)
	r.POST("/login", controllers.LoginUser)

	r.GET("/products", controllers.GetProducts)
	r.GET("/products/:id", controllers.GetProductsById)

	auth := r.Group("/", middleware.JWTAuthMiddleware())
	{
		auth.GET("/profile", router.Profile)
	}
	products := r.Group("/products", middleware.JWTAuthMiddleware())
	{
		products.POST("/createProducts", middleware.AdminOnly(), controllers.CreateProduct)
		products.POST("/createCategory", middleware.AdminOnly(), controllers.CreateCategory)
		products.PUT("/updateProducts/:id", middleware.AdminOnly(), controllers.UpdateProducts)
		products.DELETE("/deleteProducts/:id", middleware.AdminOnly(), controllers.DeleteProducts)
	}
	cart := r.Group("/cart", middleware.JWTAuthMiddleware())
	{
		cart.POST("/add", controllers.AddToCart)
		cart.DELETE("/remove/:productID", controllers.RemoveFromCart)
		cart.GET("/", controllers.GetCart)
	}
	order := r.Group("/orders", middleware.JWTAuthMiddleware())
	{
		order.POST("/checkout", controllers.CheckOut)
	}
	r.Run()
}
