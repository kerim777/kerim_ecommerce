package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name     string `json:"name"`
	Email    string `gorm:"unique" json:"email"`
	Password string `json:"-"`
	Role     string `json:"role"`
	Address  string `json:"address"`
}

type Product struct {
	gorm.Model
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	CategoryID  uint    `json:"category_id"`
	Category    Category
}

type Category struct {
	gorm.Model
	Name     string    `json:"name"`
	Products []Product `gorm:"foreignKey:CategoryID"`
}

type Cart struct {
	gorm.Model
	UserID    uint
	User      User
	CartItems []CartItem
}

type CartItem struct {
	gorm.Model
	CartID    uint
	ProductID uint
	Product   Product
	Quantity  int
}

type Order struct {
	gorm.Model
	UserID     uint
	User       User
	OrderItems []OrderItem
	TotalPrice float64
	Status     string
	OrderedAt  time.Time
}

type OrderItem struct {
	gorm.Model
	OrderID   uint
	ProductID uint
	Product   Product
	Quantity  int
	Price     float64
}

type Review struct {
	gorm.Model
	UserID    uint
	ProductID uint
	Rating    int // 1–5 stars
	Comment   string
}

type Claims struct {
	UserId uint   `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)
