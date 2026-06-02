package jobs

import (
	"log"
	"time"

	"backend/config"
	"backend/models"
)

func StartStockChecker() {
	ticker := time.NewTicker(1 * time.Minute)
	go func() {
		for {
			<-ticker.C
			checkStockLevels()
		}
	}()
}

func checkStockLevels() {
	log.Println("Running stock check job...")

	var items []models.Item
	// Find items where current Quantity <= LowStockThreshold and IsLowStock is false
	// or Quantity > LowStockThreshold and IsLowStock is true (to reset them if stock was added outside app)
	if err := config.DB.Find(&items).Error; err != nil {
		log.Println("Error fetching items for stock check:", err)
		return
	}

	for _, item := range items {
		needsUpdate := false
		if item.Quantity <= item.LowStockThreshold && !item.IsLowStock {
			item.IsLowStock = true
			needsUpdate = true
			log.Printf("Item %s (ID: %d) flagged as Low Stock\n", item.Name, item.ID)
		} else if item.Quantity > item.LowStockThreshold && item.IsLowStock {
			item.IsLowStock = false
			needsUpdate = true
			log.Printf("Item %s (ID: %d) removed from Low Stock flag\n", item.Name, item.ID)
		}

		if needsUpdate {
			if err := config.DB.Save(&item).Error; err != nil {
				log.Printf("Error updating item %d: %v\n", item.ID, err)
			}
		}
	}
}
