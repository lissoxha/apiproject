package repository

import (
	"context"
	"testing"

	"github.com/lissoxha/apiproject/internal/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestUserRepository_CRUD(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil { t.Fatal(err) }
	if err := db.AutoMigrate(&model.User{}); err != nil { t.Fatal(err) }
	repo := NewUserRepository(db)
	ctx := context.Background()
	u := &model.User{Email: "a@b.c", Password: "x"}
	if err := repo.Create(ctx, u); err != nil { t.Fatal(err) }
	got, err := repo.GetByEmail(ctx, "a@b.c")
	if err != nil { t.Fatal(err) }
	if got.ID == 0 || got.Email != "a@b.c" { t.Fatalf("unexpected: %#v", got) }
}
