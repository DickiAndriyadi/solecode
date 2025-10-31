package repositories

import (
	"errors"
	"sync"

	"user-api/models"
)

type UserRepositories interface {
	Create(user *models.User)
	Get(id string) (*models.User, error)
	Update(user *models.User) error
	Delete(id string) error
}

type UserRepository struct {
	mu    sync.RWMutex            // mutexnya pakai RWMutex biar baca bisa barengan, tapi nulis harus antri
	users map[string]*models.User // map buat nyimpen user, key-nya ID-nya
}

// ini sebagai pengganti yang kayak nyalain "database" tapi di memori
func NewUserRepository() *UserRepository {
	return &UserRepository{
		users: make(map[string]*models.User), // disini inisialisasi mapnya
	}
}

// disini saya lock proses create nya agar tidak ada race condition
func (s *UserRepository) Create(user *models.User) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[user.ID] = user
}

// disini saya menggunakan RLock untuk membaca datanya secara bersamaan dan untuk menghindari panic error
// karena ada proses read + write di waktu yang bersamaan
func (s *UserRepository) Get(id string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, exists := s.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

// disini saya lock proses update nya agar tidak ada race condition
func (s *UserRepository) Update(user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.users[user.ID]; !exists {
		return errors.New("user not found")
	}
	s.users[user.ID] = user
	return nil
}

// disini saya lock proses delete nya agar tidak ada race condition
func (s *UserRepository) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.users[id]; !exists {
		return errors.New("user not found")
	}
	delete(s.users, id)
	return nil
}
