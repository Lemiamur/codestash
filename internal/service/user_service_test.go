package service

import (
	"errors"
	"testing"

	"codestash/internal/models"
	"codestash/internal/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserRepository - мock для UserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(user *models.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(id uint) (*models.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetByUsername(username string) (*models.User, error) {
	args := m.Called(username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(email string) (*models.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) Update(user *models.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestUserService_Register(t *testing.T) {
	t.Run("Успешная регистрация", func(t *testing.T) {
		// Создаем mock UserRepository
		mockUserRepo := new(MockUserRepository)
		
		// Создаем userService
		userService := NewUserService(mockUserRepo)

		// Настраиваем ожидания для mock
		mockUserRepo.On("GetByUsername", "testuser").Return(nil, errors.New("user not found")).Once()
		mockUserRepo.On("GetByEmail", "test@example.com").Return(nil, errors.New("user not found")).Once()
		mockUserRepo.On("Create", mock.AnythingOfType("*models.User")).Return(nil).Once()

		// Вызываем тестируемую функцию
		err := userService.Register("testuser", "test@example.com", "password123")

		// Проверяем результат
		assert.NoError(t, err)

		// Проверяем, что mock был вызван с правильными аргументами
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("Пользователь с таким именем уже существует", func(t *testing.T) {
		// Создаем mock UserRepository
		mockUserRepo := new(MockUserRepository)
		
		// Создаем userService
		userService := NewUserService(mockUserRepo)

		// Настраиваем ожидания для mock
		existingUser := &models.User{UserID: 1, Username: "testuser", Email: "existing@example.com"}
		mockUserRepo.On("GetByUsername", "testuser").Return(existingUser, nil).Once()

		// Вызываем тестируемую функцию
		err := userService.Register("testuser", "test@example.com", "password123")

		// Проверяем результат
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "пользователь с именем 'testuser' уже существует")
		}

		// Проверяем, что mock был вызван с правильными аргументами
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("Пользователь с таким email уже существует", func(t *testing.T) {
		// Создаем mock UserRepository
		mockUserRepo := new(MockUserRepository)
		
		// Создаем userService
		userService := NewUserService(mockUserRepo)

		// Настраиваем ожидания для mock
		mockUserRepo.On("GetByUsername", "testuser").Return(nil, errors.New("user not found")).Once()
		existingUser := &models.User{UserID: 1, Username: "existinguser", Email: "test@example.com"}
		mockUserRepo.On("GetByEmail", "test@example.com").Return(existingUser, nil).Once()

		// Вызываем тестируемую функцию
		err := userService.Register("testuser", "test@example.com", "password123")

		// Проверяем результат
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "пользователь с email 'test@example.com' уже существует")
		}

		// Проверяем, что mock был вызван с правильными аргументами
		mockUserRepo.AssertExpectations(t)
	})
}

func TestUserService_Login(t *testing.T) {
	t.Run("Успешный вход", func(t *testing.T) {
		// Создаем mock UserRepository
		mockUserRepo := new(MockUserRepository)
		
		// Создаем userService
		userService := NewUserService(mockUserRepo)

		// Создаем хешированный пароль
		hashedPassword, _ := utils.HashPassword("password123")

		// Создаем тестового пользователя
		testUser := &models.User{
			UserID:       1,
			Username:     "testuser",
			Email:        "test@example.com",
			PasswordHash: hashedPassword,
			Role:         "user",
		}

		// Настраиваем ожидания для mock
		mockUserRepo.On("GetByUsername", "testuser").Return(testUser, nil).Once()

		// Вызываем тестируемую функцию
		user, err := userService.Login("testuser", "password123")

		// Проверяем результат
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, "testuser", user.Username)

		// Проверяем, что mock был вызван с правильными аргументами
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("Неверное имя пользователя", func(t *testing.T) {
		// Создаем mock UserRepository
		mockUserRepo := new(MockUserRepository)
		
		// Создаем userService
		userService := NewUserService(mockUserRepo)

		// Настраиваем ожидания для mock
		mockUserRepo.On("GetByUsername", "testuser").Return(nil, errors.New("user not found")).Once()

		// Вызываем тестируемую функцию
		user, err := userService.Login("testuser", "password123")

		// Проверяем результат
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "пользователь 'testuser' не найден")
		}
		assert.Nil(t, user)

		// Проверяем, что mock был вызван с правильными аргументами
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("Неверный пароль", func(t *testing.T) {
		// Создаем mock UserRepository
		mockUserRepo := new(MockUserRepository)
		
		// Создаем userService
		userService := NewUserService(mockUserRepo)

		// Создаем хешированный пароль
		hashedPassword, _ := utils.HashPassword("correctpassword")

		// Создаем тестового пользователя
		testUser := &models.User{
			UserID:       1,
			Username:     "testuser",
			Email:        "test@example.com",
			PasswordHash: hashedPassword,
			Role:         "user",
		}

		// Настраиваем ожидания для mock
		mockUserRepo.On("GetByUsername", "testuser").Return(testUser, nil).Once()

		// Вызываем тестируемую функцию
		user, err := userService.Login("testuser", "wrongpassword")

		// Проверяем результат
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "неверный пароль для пользователя 'testuser'")
		}
		assert.Nil(t, user)

		// Проверяем, что mock был вызван с правильными аргументами
		mockUserRepo.AssertExpectations(t)
	})
}

func TestUserService_GetProfile(t *testing.T) {
	t.Run("Успешное получение профиля", func(t *testing.T) {
		// Создаем mock UserRepository
		mockUserRepo := new(MockUserRepository)
		
		// Создаем userService
		userService := NewUserService(mockUserRepo)

		// Создаем тестового пользователя
		testUser := &models.User{
			UserID:   1,
			Username: "testuser",
			Email:    "test@example.com",
			Role:     "user",
		}

		// Настраиваем ожидания для mock
		mockUserRepo.On("GetByID", uint(1)).Return(testUser, nil).Once()

		// Вызываем тестируемую функцию
		user, err := userService.GetProfile(1)

		// Проверяем результат
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, "testuser", user.Username)

		// Проверяем, что mock был вызван с правильными аргументами
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("Пользователь не найден", func(t *testing.T) {
		// Создаем mock UserRepository
		mockUserRepo := new(MockUserRepository)
		
		// Создаем userService
		userService := NewUserService(mockUserRepo)

		// Настраиваем ожидания для mock
		mockUserRepo.On("GetByID", uint(1)).Return(nil, errors.New("user not found")).Once()

		// Вызываем тестируемую функцию
		user, err := userService.GetProfile(1)

		// Проверяем результат
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "не удалось получить профиль пользователя")
		}
		assert.Nil(t, user)

		// Проверяем, что mock был вызван с правильными аргументами
		mockUserRepo.AssertExpectations(t)
	})
}

func TestUserService_UpdateProfile(t *testing.T) {
	t.Run("Успешное обновление профиля", func(t *testing.T) {
		// Создаем mock UserRepository
		mockUserRepo := new(MockUserRepository)
		
		// Создаем userService
		userService := NewUserService(mockUserRepo)

		// Создаем тестового пользователя
		testUser := &models.User{
			UserID:   1,
			Username: "testuser",
			Email:    "test@example.com",
			Role:     "user",
		}

		// Настраиваем ожидания для mock
		mockUserRepo.On("GetByID", uint(1)).Return(testUser, nil).Once()
		mockUserRepo.On("GetByUsername", "newuser").Return(nil, errors.New("user not found")).Once()
		mockUserRepo.On("GetByEmail", "new@example.com").Return(nil, errors.New("user not found")).Once()
		mockUserRepo.On("Update", mock.AnythingOfType("*models.User")).Return(nil).Once()

		// Вызываем тестируемую функцию
		err := userService.UpdateProfile(1, "newuser", "new@example.com")

		// Проверяем результат
		assert.NoError(t, err)

		// Проверяем, что mock был вызван с правильными аргументами
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("Пользователь не найден", func(t *testing.T) {
		// Создаем mock UserRepository
		mockUserRepo := new(MockUserRepository)
		
		// Создаем userService
		userService := NewUserService(mockUserRepo)

		// Настраиваем ожидания для mock
		mockUserRepo.On("GetByID", uint(1)).Return(nil, errors.New("user not found")).Once()

		// Вызываем тестируемую функцию
		err := userService.UpdateProfile(1, "newuser", "new@example.com")

		// Проверяем результат
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "не удалось получить пользователя с ID 1")
		}

		// Проверяем, что mock был вызван с правильными аргументами
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("Пользователь с новым именем уже существует", func(t *testing.T) {
		// Создаем mock UserRepository
		mockUserRepo := new(MockUserRepository)
		
		// Создаем userService
		userService := NewUserService(mockUserRepo)

		// Создаем тестового пользователя
		testUser := &models.User{
			UserID:   1,
			Username: "testuser",
			Email:    "test@example.com",
			Role:     "user",
		}

		// Создаем существующего пользователя с новым именем
		existingUser := &models.User{
			UserID:   2,
			Username: "newuser",
			Email:    "existing@example.com",
			Role:     "user",
		}

		// Настраиваем ожидания для mock
		mockUserRepo.On("GetByID", uint(1)).Return(testUser, nil).Once()
		mockUserRepo.On("GetByUsername", "newuser").Return(existingUser, nil).Once()

		// Вызываем тестируемую функцию
		err := userService.UpdateProfile(1, "newuser", "new@example.com")

		// Проверяем результат
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "пользователь с именем 'newuser' уже существует")
		}

		// Проверяем, что mock был вызван с правильными аргументами
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("Пользователь с новым email уже существует", func(t *testing.T) {
		// Создаем mock UserRepository
		mockUserRepo := new(MockUserRepository)
		
		// Создаем userService
		userService := NewUserService(mockUserRepo)

		// Создаем тестового пользователя
		testUser := &models.User{
			UserID:   1,
			Username: "testuser",
			Email:    "test@example.com",
			Role:     "user",
		}

		// Создаем существующего пользователя с новым email
		existingUser := &models.User{
			UserID:   2,
			Username: "existinguser",
			Email:    "new@example.com",
			Role:     "user",
		}

		// Настраиваем ожидания для mock
		mockUserRepo.On("GetByID", uint(1)).Return(testUser, nil).Once()
		mockUserRepo.On("GetByUsername", "newuser").Return(nil, errors.New("user not found")).Once()
		mockUserRepo.On("GetByEmail", "new@example.com").Return(existingUser, nil).Once()

		// Вызываем тестируемую функцию
		err := userService.UpdateProfile(1, "newuser", "new@example.com")

		// Проверяем результат
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "пользователь с email 'new@example.com' уже существует")
		}

		// Проверяем, что mock был вызван с правильными аргументами
		mockUserRepo.AssertExpectations(t)
	})
}