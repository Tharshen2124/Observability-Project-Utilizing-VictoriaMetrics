package users

import (
	"errors"
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func testCreateUserDuplicateKeys(t *testing.T) {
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

	if err := db.Exec(`CREATE TEMPORARY TABLE users (
		id text PRIMARY KEY,
		name text NOT NULL,
		email text NOT NULL UNIQUE,
		created_at timestamptz
	)`).Error; err != nil {
		t.Fatalf("create users table: %v", err)
	}

	store := NewPostgresUserStore(db)
	first := User{ID: "1", Name: "joe", Email: "joe@gmail.com"}
	if err := store.CreateUser(first); err != nil {
		t.Fatalf("create first user: %v", err)
	}

	err = store.CreateUser(User{ID: "1", Name: "ada", Email: "ada@gmail.com"})
	if !errors.Is(err, ErrIDTaken) {
		t.Fatalf("duplicate id error = %v, expected %v", err, ErrIDTaken)
	}
	if errors.Is(err, ErrEmailTaken) {
		t.Fatalf("duplicate id error = %v, must not be %v", err, ErrEmailTaken)
	}

	err = store.CreateUser(User{ID: "2", Name: "ada", Email: "joe@gmail.com"})
	if !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("duplicate email error = %v, expected %v", err, ErrEmailTaken)
	}
}
