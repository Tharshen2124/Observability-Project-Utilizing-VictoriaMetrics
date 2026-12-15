package product

import (
	"errors"
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func testCreateProductDuplicateKeys(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run the Postgres store test")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database connection: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	if err := db.Exec(`CREATE TEMPORARY TABLE products (
		id text PRIMARY KEY,
		name text NOT NULL,
		description text,
		price double precision,
		stock integer,
		created_at timestamptz
	)`).Error; err != nil {
		t.Fatalf("create products table: %v", err)
	}

	store := NewPostgresProductStore(db)
	first := Product{ID: "1", Name: "Pen", Description: "Blue ink", Price: 2.5, Stock: 10}
	if err := store.CreateProduct(first); err != nil {
		t.Fatalf("create first product: %v", err)
	}

	err = store.CreateProduct(Product{ID: "1", Name: "Book", Description: "Paper", Price: 5, Stock: 3})
	if !errors.Is(err, ErrIDTaken) {
		t.Fatalf("duplicate id error = %v, expected %v", err, ErrIDTaken)
	}
}
