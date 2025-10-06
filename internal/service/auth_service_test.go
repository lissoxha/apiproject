package service

import (
	"context"
	"testing"

	"github.com/lissoxha/apiproject/internal/model"
	"github.com/lissoxha/apiproject/internal/repository"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestAuth_RegisterAndLogin(t *testing.T) {
	db, _ := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	db.AutoMigrate(&model.User{})
	users := repository.NewUserRepository(db)
	auth := NewAuthService(users)
	ctx := context.Background()
	if err := auth.Register(ctx, "u@ex.com", "password"); err != nil { t.Fatal(err) }
	tok, err := auth.Login(ctx, "u@ex.com", "password", "secret")
	if err != nil || tok == "" { t.Fatalf("login failed: %v", err) }
}
