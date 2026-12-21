package main

import (
	"fmt"
	"os"

	"github/johnelipse/orderflow/config"
	"github/johnelipse/orderflow/initiallizers"
	"github/johnelipse/orderflow/models"
)

func init() {
	confg, err := config.Load()
	if err != nil {
		fmt.Println("Failed to load configuration:", err)
		os.Exit(1)
	}

	initiallizers.ConnectionFunction(confg)
}

func main() {
	fmt.Println("Migrations started....")

	err := initiallizers.DB.AutoMigrate(
		&models.User{},
		&models.Session{},
		&models.Tenant{},
		&models.TenantMember{},
		&models.Invitation{},
		&models.Category{},
		&models.Product{},
		&models.Inventory{},
		&models.StockMovement{},
		&models.Customer{},
		&models.Order{},
		&models.OrderItem{},
		&models.OrderStatusHistory{},
		&models.AuditLog{},
		&models.Notification{},
		&models.NotificationLog{},
		&models.OutboxEvent{},
		&models.IdempotencyKey{},
	)
	if err != nil {
		fmt.Println("Failed to run migrations:", err)
		os.Exit(1)
	}

	fmt.Println("Migrations completed successfully.")
}
