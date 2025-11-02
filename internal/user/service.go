package user

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"go-ecommerce/internal/store"
)

type Service interface {
	Register(input RegisterInput) (*User, error)
	// Login ...
}

type service struct {
	repo user.Repository
	db   *gorm.DB
}

type RegisterInput struct {
	Name     string
	Email    string
	Phone    string
	Password string
}

func NewService(repo Repository, db *gorm.DB) Service {
	return &service{repo, db}
}

func (s *service) Register(input RegisterInput) (*User, error) {
	// check unique email/phone
	if existing, _ := s.repo.FindByEmail(input.Email); existing != nil {
		return nil, errors.New("email already used")
	}

	// hash password
	hashed, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

	u := &User{
		Name:     input.Name,
		Email:    input.Email,
		Phone:    input.Phone,
		Password: string(hashed),
		IsAdmin:  false,
	}

	tx := s.db.Begin()
	if err := tx.Create(u).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// create store automatically
	storeRepo := store.NewRepository(tx)
	st := &store.Store{
		Name:   u.Name + " Store",
		UserID: u.ID,
	}
	if err := tx.Create(st).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	tx.Commit()
	// don't return password
	u.Password = ""
	return u, nil
}
