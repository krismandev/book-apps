package usecase

import (
	"context"
	"time"

	"book-apps/infrastructure/cache"
	"book-apps/internal/config"
	"book-apps/internal/domain"
	"book-apps/utils"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase struct {
	userRepo domain.UserRepository
	redis    *cache.RedisConnection
	config   *config.Config
}

type JWTClaims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func NewAuthUsecase(userRepo domain.UserRepository, redis *cache.RedisConnection, cfg *config.Config) *AuthUsecase {
	return &AuthUsecase{
		userRepo: userRepo,
		redis:    redis,
		config:   cfg,
	}
}

func (u *AuthUsecase) Register(ctx context.Context, req domain.RegisterRequest) (*domain.User, error) {

	existingUser, err := u.userRepo.FindByUsername(req.Username)
	if err != nil {
		return nil, &utils.InternalServerError{Message: "Failed to check existing user"}
	}
	if existingUser != nil {
		return nil, &utils.ConflictError{Message: "Username already exists"}
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, &utils.InternalServerError{Message: "Failed to hash password"}
	}

	userId := uuid.New().String()
	user := &domain.User{
		ID:       userId,
		Username: req.Username,
		Password: string(hashedPassword),
		Email:    req.Email,
	}

	if err := u.userRepo.Create(user); err != nil {
		return nil, &utils.InternalServerError{Message: "Failed to create user"}
	}

	return user, nil
}

func (u *AuthUsecase) Login(ctx context.Context, req domain.LoginRequest) (*domain.TokenResponse, error) {
	user, err := u.userRepo.FindByUsername(req.Username)
	if err != nil {
		return nil, &utils.InternalServerError{Message: "Failed to fetch user"}
	}
	if user == nil {
		return nil, &utils.UnauthorizedError{Message: "Invalid credentials"}
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, &utils.UnauthorizedError{Message: "Invalid credentials"}
	}

	expiresAt := time.Now().Add(time.Duration(u.config.JWTExpiryHours) * time.Hour)
	claims := JWTClaims{
		UserID:   user.ID,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(u.config.JWTSecret))
	if err != nil {
		return nil, &utils.InternalServerError{Message: "Failed to generate token"}
	}

	return &domain.TokenResponse{
		Token:     tokenString,
		ExpiresAt: expiresAt.Unix(),
	}, nil
}

func (u *AuthUsecase) ValidateToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(u.config.JWTSecret), nil
	})

	if err != nil {
		return nil, &utils.UnauthorizedError{Message: "Invalid token"}
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, &utils.UnauthorizedError{Message: "Invalid token"}
	}

	return claims, nil
}

func (u *AuthUsecase) GetUserByID(ctx context.Context, id uint) (*domain.User, error) {
	user, err := u.userRepo.FindByID(id)
	if err != nil {
		return nil, &utils.InternalServerError{Message: "Failed to fetch user"}
	}
	if user == nil {
		return nil, &utils.NotFoundError{Message: "User not found"}
	}
	return user, nil
}
