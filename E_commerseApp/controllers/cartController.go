package controllers

import (
	"ecomApp/helper"
	"ecomApp/initializers"
	"ecomApp/models"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AddToCart(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req helper.AddToCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	var product models.Product
	if err := initializers.DB.First(&product, req.ProductId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	var cart models.Cart
	if err := initializers.DB.Where("user_id = ?", userID).First(&cart).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			cart = models.Cart{UserID: userID}
			if err := initializers.DB.Create(&cart).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create cart"})
				return
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
	}

	if cart.ID == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Cart ID not set"})
		return
	}

	var item models.CartItem
	err := initializers.DB.Where("cart_id = ? AND product_id = ?", cart.ID, req.ProductId).First(&item).Error
	if err == nil {
		item.Quantity += req.Quantity
		if err := initializers.DB.Save(&item).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update cart item"})
			return
		}
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		item = models.CartItem{
			CartID:    cart.ID,
			ProductID: req.ProductId,
			Quantity:  req.Quantity,
		}
		if err := initializers.DB.Create(&item).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create cart item"})
			return
		}
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database query error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Item added to cart"})
}

func RemoveFromCart(c *gin.Context) {
	userId := c.GetUint("user_id")
	productId := c.Param("productID")

	var cart models.Cart
	if err := initializers.DB.Where("user_id = ?", userId).First(&cart).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"Error": "Cart not found",
		})
		return
	}
	if err := initializers.DB.Where("cart_id = ? AND product_id = ?", cart.ID, productId).Delete(&models.CartItem{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"Error": "Cant remove item from cart",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"Message": "Deleted Successfully",
	})
}

func GetCart(c *gin.Context) {
	userId := c.GetUint("user_id")
	var cart models.Cart
	if err := initializers.DB.Preload("CartItems.Product").Where("user_id = ?", userId).First(&cart).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"Error": "Couldnt find cart ",
		})
		return
	}
	c.JSON(http.StatusOK, cart)
}
