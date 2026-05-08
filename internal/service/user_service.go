package service

import (
	"test.project/internal/models"
	"test.project/internal/repository"
)

// UserService интерфейс для бизнес-логики пользователей
type UserService interface {
	GetAllUsers() ([]models.User, error)
	GetUserByID(id int) (*models.User, error)
	CreateUser(req *models.CreateUserRequest) (*models.User, error)
	UpdateUser(id int, req *models.UpdateUserRequest) (*models.User, error)
	DeleteUser(id int) error
}

// userService реализация UserService
type userService struct {
	userRepo repository.UserRepository
}

// NewUserService создает новый экземпляр UserService
func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

func (s *userService) GetAllUsers() ([]models.User, error) {
	// TODO: добавить бизнес-логику (валидация, фильтрация и т.д.)
	return s.userRepo.GetAll()
}

func (s *userService) GetUserByID(id int) (*models.User, error) {
	// TODO: добавить бизнес-логику
	return s.userRepo.GetByID(id)
}

func (s *userService) CreateUser(req *models.CreateUserRequest) (*models.User, error) {
	// TODO: добавить валидацию, хеширование пароля и т.д.
	user := &models.User{
		Email:     req.Email,
		Username:  req.Username,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}
	
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}
	
	return user, nil
}

func (s *userService) UpdateUser(id int, req *models.UpdateUserRequest) (*models.User, error) {
	// TODO: добавить бизнес-логику
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	// Обновление полей
	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.Username != nil {
		user.Username = *req.Username
	}
	if req.FirstName != nil {
		user.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		user.LastName = *req.LastName
	}
	
	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}
	
	return user, nil
}

func (s *userService) DeleteUser(id int) error {
	// TODO: добавить бизнес-логику
	return s.userRepo.Delete(id)
}
