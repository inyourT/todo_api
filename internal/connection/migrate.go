package connection

import (
	"log"

	"github.com/inyourT/todo_api/internal/domain"
	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&domain.Customer{},
	)
	if err != nil {
		log.Fatal("auto migrate failed: ", err)
	}
}