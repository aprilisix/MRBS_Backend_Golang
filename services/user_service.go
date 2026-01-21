package services

import (
	"errors"
	"go_demo/models"
	"go_demo/repositories"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	Repo        *repositories.UserRepository
	SessionRepo *repositories.SessionRepository
}

func (s *UserService) GetUsers() ([]models.User, error) {
	return s.Repo.FindAll()
}

func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	return s.Repo.FindByID(id)
}

func (s *UserService) CreateUser(user *models.User, password string) error {
	if password == "" {
		return errors.New("password is required")
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hash)
	return s.Repo.Create(user)
}

func (s *UserService) UpdateUser(id uint, user *models.User) (*models.User, error) {
	return s.Repo.Update(id, user)
}

func (s *UserService) DeleteUser(id uint) error {
	return s.Repo.Delete(id)
}

func (s *UserService) Login(email, password string) (*models.User, error) {
	user, err := s.Repo.FindByEmail(email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	); err != nil {
		return nil, errors.New("invalid email or password")
	}

	return user, nil
}


// auth login / logout
func (s *UserService) CreateSession(userID uint, token string) error {
	session := &models.UserSession{
		UserID: userID,
		Token:  token,
	}
	return s.SessionRepo.Create(session)
}

func (s *UserService) DeleteSession(token string) error {
	return s.SessionRepo.DeleteByToken(token)
}
