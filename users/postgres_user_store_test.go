package users

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// openTestDB connects to the database in TEST_DATABASE_URL and gives the test
// an empty users table. It skips the test when the variable is not set.
func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run the Postgres store tests")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.Migrator().DropTable(&User{}); err != nil {
		t.Fatalf("drop users table: %v", err)
	}
	if err := db.AutoMigrate(&User{}); err != nil {
		t.Fatalf("migrate users table: %v", err)
	}
	return db
}

func TestDbStoreCreateUserRejectsDuplicateEmail(t *testing.T) {
	store := NewPostgresUserStore(openTestDB(t))

	if err := store.CreateUser(User{ID: "1", Name: "Ada", Email: "ada@example.com"}); err != nil {
		t.Fatalf("create first user: %v", err)
	}

	err := store.CreateUser(User{ID: "2", Name: "Grace", Email: "ada@example.com"})
	if !errors.Is(err, ErrDuplicateEmail) {
		t.Fatalf("second create error = %v, expected %v", err, ErrDuplicateEmail)
	}

	if _, err := store.GetUser("2"); !errors.Is(err, ErrorNotFound) {
		t.Fatalf("duplicate email was stored: err = %v", err)
	}
}

func TestDbStoreCreateUserConcurrentDuplicateEmail(t *testing.T) {
	store := NewPostgresUserStore(openTestDB(t))

	const requests = 8
	var wg sync.WaitGroup
	results := make([]error, requests)
	start := make(chan struct{})

	for i := range requests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results[i] = store.CreateUser(User{
				ID:    fmt.Sprintf("user-%d", i),
				Name:  "Ada",
				Email: "race@example.com",
			})
		}()
	}

	close(start)
	wg.Wait()

	var created int
	for _, err := range results {
		switch {
		case err == nil:
			created++
		case !errors.Is(err, ErrDuplicateEmail):
			t.Fatalf("unexpected create error: %v", err)
		}
	}

	if created != 1 {
		t.Fatalf("created %d users with one email, expected 1", created)
	}

	var rows int64
	if err := store.db.Model(&User{}).Where("email = ?", "race@example.com").Count(&rows).Error; err != nil {
		t.Fatalf("count users: %v", err)
	}
	if rows != 1 {
		t.Fatalf("users with the email = %d, expected 1", rows)
	}
}
