package service

import (
	"fmt"

	"codestash/internal/core/domain"
	"codestash/internal/models"
	"codestash/internal/utils"

	"golang.org/x/crypto/bcrypt"
)

// UserService интерфейс для работы с пользователями
type UserService interface {
	Register(username, email, password string) error
	Login(username, password string) (*models.User, error)
	GetProfile(userID uint) (*models.User, error)
	UpdateProfile(userID uint, username, email string) error
}

// userService реализация UserService
type userService struct {
	userRepo domain.UserRepository
}

// NewUserService создает новый экземпляр userService
func NewUserService(userRepo domain.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

// Register регистрирует нового пользователя
func (s *userService) Register(username, email, password string) error {
	// Проверка, существует ли пользователь с таким именем или email
	if _, err := s.userRepo.GetByUsername(username); err == nil {
		return fmt.Errorf("пользователь с именем '%s' уже существует", username)
	}

	if _, err := s.userRepo.GetByEmail(email); err == nil {
		return fmt.Errorf("пользователь с email '%s' уже существует", email)
	}

	// Хеширование пароля
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return fmt.Errorf("не удалось хешировать пароль: %w", err)
	}

	// Создание нового пользователя
	user := &models.User{
		Username:     username,
		Email:        email,
		PasswordHash: hashedPassword,
		Role:         "user",
	}

	// Сохранение пользователя в базе данных
	if err := s.userRepo.Create(user); err != nil {
		return fmt.Errorf("не удалось создать пользователя '%s': %w", username, err)
	}

	return nil
}

// Login выполняет вход пользователя
func (s *userService) Login(username, password string) (*models.User, error) {
	// Получение пользователя по имени
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("пользователь '%s' не найден: %w", username, err)
	}

	// Проверка пароля
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, fmt.Errorf("неверный пароль для пользователя '%s': %w", username, err)
	}

	return user, nil
}

// GetProfile получает профиль пользователя
func (s *userService) GetProfile(userID uint) (*models.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить профиль пользователя: %w", err)
	}
	return user, nil
}

// UpdateProfile обновляет профиль пользователя
func (s *userService) UpdateProfile(userID uint, username, email string) error {
	// Получение пользователя
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return fmt.Errorf("не удалось получить пользователя с ID %d: %w", userID, err)
	}

	// Проверка, существует ли пользователь с новым именем (если оно изменено)
	if username != user.Username {
		if _, err := s.userRepo.GetByUsername(username); err == nil {
			return fmt.Errorf("пользователь с именем '%s' уже существует", username)
		}
		user.Username = username
	}

	// Проверка, существует ли пользователь с новым email (если он изменен)
	if email != user.Email {
		if _, err := s.userRepo.GetByEmail(email); err == nil {
			return fmt.Errorf("пользователь с email '%s' уже существует", email)
		}
		user.Email = email
	}

	// Обновление пользователя в базе данных
	if err := s.userRepo.Update(user); err != nil {
		return fmt.Errorf("не удалось обновить профиль пользователя с ID %d: %w", userID, err)
	}

	return nil
}
