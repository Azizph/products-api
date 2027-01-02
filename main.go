package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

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
	router.GET("/sellers", getSellers)
	router.POST("/sellers", createSeller)
	router.GET("/products", getProducts)
	router.GET("/products/:id", getProductByID)
	router.POST("/products", createProduct)

	router.Run(":8080")
}

func getSellers(c *gin.Context) {
	var sellers []Seller
	db.Find(&sellers)
	c.JSON(http.StatusOK, sellers)
}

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

func getProducts(c *gin.Context) {
	var products []Product
	db.Find(&products)
	c.JSON(http.StatusOK, products)
}

func getProductByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	var product Product
	if err := db.First(&product, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch product"})
		return
	}
	c.JSON(http.StatusOK, product)
}

func createProduct(c *gin.Context) {
	log.Println("[1. ROUTER] Request arrived at POST /products")

	var newProduct Product
	if err := c.ShouldBindJSON(&newProduct); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	log.Printf("[2. DESERIALIZED] JSON unpacked into Go struct: %+v\n", newProduct)

	var seller Seller
	if err := db.Debug().First(&seller, newProduct.SellerID).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Seller not found"})
		return
	}

	log.Println("[3. ORM -> SQLITE] Running SQL INSERT...")
	if err := db.Debug().Create(&newProduct).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create product"})
		return
	}

	log.Printf("[4. SERIALIZING] Converting struct (ID=%d) back to JSON\n", newProduct.ID)
	c.JSON(http.StatusCreated, newProduct)
}
