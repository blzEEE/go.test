package repository

import "test.project/internal/models"

// UserRepository интерфейс для работы с пользователями
type UserRepository interface {
	GetAll() ([]models.User, error)
	GetByID(id int) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	Create(user *models.User) error
	Update(user *models.User) error
	Delete(id int) error
}

// userRepository реализация UserRepository
type userRepository struct {
	// TODO: добавить подключение к БД
}

// NewUserRepository создает новый экземпляр UserRepository
func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (r *userRepository) GetAll() ([]models.User, error) {
	// TODO: реализовать получение всех пользователей из БД
	return []models.User{}, nil
}

func (r *userRepository) GetByID(id int) (*models.User, error) {
	// TODO: реализовать получение пользователя по ID
	return nil, nil
}

func (r *userRepository) GetByEmail(email string) (*models.User, error) {
	// TODO: реализовать получение пользователя по email
	return nil, nil
}

func (r *userRepository) Create(user *models.User) error {
	// TODO: реализовать создание пользователя
	return nil
}

func (r *userRepository) Update(user *models.User) error {
	// TODO: реализовать обновление пользователя
	return nil
}

func (r *userRepository) Delete(id int) error {
	// TODO: реализовать удаление пользователя
	return nil
}
