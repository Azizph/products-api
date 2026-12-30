package main

import (
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// 1. Database Models
type Seller struct {
	ID       uint      `gorm:"primaryKey" json:"id"`
	Name     string    `gorm:"not null" json:"name" binding:"required"`
	Products []Product `json:"products,omitempty"`
}

type Product struct {
	ID       uint    `gorm:"primaryKey" json:"id"`
	Name     string  `gorm:"not null" json:"name" binding:"required"`
	Price    float64 `gorm:"not null" json:"price" binding:"required,gt=0"`
	SellerID uint    `gorm:"not null" json:"seller_id" binding:"required"`
	Seller   *Seller `json:"seller,omitempty"`
}

var db *gorm.DB

func initDB() {
	dbFile := os.Getenv("DB_FILE")
	if dbFile == "" {
		dbFile = "products.db"
	}

	var err error
	db, err = gorm.Open(sqlite.Open(dbFile+"?_pragma=foreign_keys(1)"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := db.AutoMigrate(&Seller{}, &Product{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
}

func main() {
	initDB()

	router := gin.Default()

	// Seller routes
	router.GET("/sellers", getSellers)
	router.POST("/sellers", createSeller)

	// Product routes
	router.GET("/products", getProducts)
	router.GET("/products/:id", getProductByID)
	router.POST("/products", createProduct)

	router.Run(":8080")
}

// GET /sellers - List all sellers
func getSellers(c *gin.Context) {
	var sellers []Seller
	db.Find(&sellers)
	c.JSON(http.StatusOK, sellers)
}

// POST /sellers - Create a new seller
func createSeller(c *gin.Context) {
	var newSeller Seller

	if err := c.ShouldBindJSON(&newSeller); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Create(&newSeller).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create seller"})
		return
	}

	c.JSON(http.StatusCreated, newSeller)
}

// GET /products - List all products
func getProducts(c *gin.Context) {
	var products []Product
	db.Find(&products)
	c.JSON(http.StatusOK, products)
}

// GET /products/:id - Get one product (404 if not found)
func getProductByID(c *gin.Context) {
	var product Product
	result := db.First(&product, c.Param("id"))

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, product)
}

// POST /products - Create a product (rejects empty/missing name with 400)
func createProduct(c *gin.Context) {
	var newProduct Product

	if err := c.ShouldBindJSON(&newProduct); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var seller Seller
	if err := db.First(&seller, newProduct.SellerID).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Seller not found"})
		return
	}

	if err := db.Create(&newProduct).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create product"})
		return
	}

	c.JSON(http.StatusCreated, newProduct)
}
