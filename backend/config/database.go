package config

import (
	"fmt"
	"log"
	"os"

	"backend/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		host, user, password, dbname, port)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	DB = db
	log.Println("Database connected successfully.")

	err = DB.AutoMigrate(&models.User{}, &models.Category{}, &models.Item{}, &models.AuditLog{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
	
	seedDatabase()
}

func seedDatabase() {
	var count int64
	DB.Model(&models.User{}).Count(&count)
	if count == 0 {
		managerHash, _ := bcrypt.GenerateFromPassword([]byte("manager123"), bcrypt.DefaultCost)
		staffHash, _ := bcrypt.GenerateFromPassword([]byte("staff123"), bcrypt.DefaultCost)

		users := []models.User{
			{Username: "manager", PasswordHash: string(managerHash), Role: "manager"},
			{Username: "staff", PasswordHash: string(staffHash), Role: "staff"},
		}
		DB.Create(&users)

		categories := []models.Category{
			{Name: "Electronics", Description: "Electronic devices"},
			{Name: "Office Supplies", Description: "Pens, paper, etc."},
		}
		DB.Create(&categories)
		
		items := []models.Item{
			{Name: "Laptop", CategoryID: 1, Quantity: 15, LowStockThreshold: 10},
			{Name: "Mouse", CategoryID: 1, Quantity: 5, LowStockThreshold: 10, IsLowStock: true},
			{Name: "Notebook", CategoryID: 2, Quantity: 50, LowStockThreshold: 20},
		}
		DB.Create(&items)

		log.Println("Database seeded with initial data.")
	}
}
