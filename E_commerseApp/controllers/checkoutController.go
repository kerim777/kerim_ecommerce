package controllers

import (
	"ecomApp/initializers"
	"ecomApp/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CheckOut(c *gin.Context) {
	userId, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"Error": "User Unauthorized",
		})
		return
	}
	var cart models.Cart
	if err := initializers.DB.Preload("CartItems.Product").Where("user_id = ?", userId).First(&cart).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"Error": "Couldnt find the cart",
		})
		return
	}
	if len(cart.CartItems) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"Error": "There isnt any item in cart",
		})
		return
	}

	order := models.Order{
		UserID:     userId.(uint),
		Status:     "pending",
		OrderedAt:  time.Now(),
		OrderItems: []models.OrderItem{},
	}

	var total float64
	for _, item := range cart.CartItems {
		orderItem := models.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.Product.Price,
		}
		total += float64(item.Quantity) * item.Product.Price
		order.OrderItems = append(order.OrderItems, orderItem)
	}
	order.TotalPrice = total

	err := initializers.DB.Transaction(func(tx *gorm.DB) error {
		if err := initializers.DB.Create(&order).Error; err != nil {
			return err
		}
		if err := tx.Where("cart_id = ?", cart.ID).Delete(&models.CartItem{}).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"Error": "Can not Chaeckout",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"Message": "Checkout Successfully",
		"Order":   order,
	})
}
