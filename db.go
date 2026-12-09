package main

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// openDB returns a connection pool. Open it once in main and pass it down.
func openDB(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}
