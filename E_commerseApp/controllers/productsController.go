package controllers

import (
	"ecomApp/helper"
	"ecomApp/initializers"
	"ecomApp/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetProducts(c *gin.Context) {
	var products []models.Product
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offst := (page - 1) * limit
	if err := initializers.DB.Preload("Category").Limit(limit).Offset(offst).Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"Error": "couldnt get products",
		})
		return
	}
	c.JSON(http.StatusOK, products)
}

func GetProductsById(c *gin.Context) {
	id := c.Param("id")
	var products []models.Product
	if err := initializers.DB.Preload("Category").Find(&products, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"Error": "Couldnt get products by id",
		})
		return
	}
	c.JSON(http.StatusOK, products)
}

func CreateProduct(c *gin.Context) {
	var req helper.ProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"Error": "Invalid Request",
		})
		return
	}
	products := models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		CategoryID:  req.CategoryId,
	}
	if err := initializers.DB.Create(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"Error": "Failed to create",
		})
		return
	}
	c.JSON(http.StatusOK, products)
}

func UpdateProducts(c *gin.Context) {
	id := c.Param("id")
	_, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"Error": "You are not unauthorized",
		})
		return
	}
	var req helper.ProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"Error": err.Error(),
		})
		return
	}
	var product models.Product
	if err := initializers.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "product not found",
		})
		return
	}
	product.Name = req.Name
	product.Description = req.Description
	product.Price = req.Price
	product.Stock = req.Stock
	product.CategoryID = req.CategoryId
	if err := initializers.DB.Save(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"Error": "Couldnt Update",
		})
		return
	}
	c.JSON(http.StatusOK, product)
}

func DeleteProducts(c *gin.Context) {
	id := c.Param("id")
	_, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"Error": "You are not unauthorized",
		})
		return
	}
	var product models.Product
	if err := initializers.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "product not found",
		})
		return
	}
	if err := initializers.DB.Delete(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"Error": "Couldnt Delete",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"succes": "deleted successfully"})
}

func CreateCategory(c *gin.Context) {
	var req helper.CategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"Error": "Invalid Request",
		})
		return
	}
	category := models.Category{
		Name: req.Name,
	}
	if err := initializers.DB.Create(&category).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"Error": "Failed to create category",
		})
		return
	}
	c.JSON(http.StatusOK, category)
}
