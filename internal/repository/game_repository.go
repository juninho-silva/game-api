package repository

import (
	"errors"
	"game-api/models"
	"sync"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound      = errors.New("game not found")
	ErrAlreadyExists = errors.New("game already exists")
)

type GameRepository interface {
	FindAll() ([]models.Game, error)
	FindByID(id string) (*models.Game, error)
	Save(game *models.Game) error
	UpdateByID(id string, game *models.Game) error
	DeleteByID(id string) error
}

type GameStorage struct {
	data map[string]models.Game
	lock sync.RWMutex
}

func NewGameStorage() *GameStorage {
	storage := &GameStorage{
		data: make(map[string]models.Game),
	}
	storage.seedData()
	return storage
}

func (s *GameStorage) seedData() {
	initialGames := []models.Game{
		{
			ID:          uuid.New().String(),
			Title:       "The Witcher 3",
			Genre:       "Action RPG",
			ReleaseYear: 2015,
			Platform:    "PC, PlayStation, Xbox",
			Publisher:   "CD Projekt",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          uuid.New().String(),
			Title:       "Baldurs Gate 3",
			Genre:       "RPG",
			ReleaseYear: 2023,
			Platform:    "PC, PlayStation 5",
			Publisher:   "Larian Studios",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	for _, game := range initialGames {
		s.data[game.ID] = game
	}
}

func (s *GameStorage) FindAll() ([]models.Game, error) {
	s.lock.RLock()
	defer s.lock.RUnlock()

	result := make([]models.Game, 0, len(s.data))
	for _, g := range s.data {
		result = append(result, g)
	}

	return result, nil
}

func (s *GameStorage) FindByID(id string) (*models.Game, error) {
	s.lock.RLock()
	defer s.lock.RUnlock()

	game, found := s.data[id]
	if !found {
		return nil, ErrNotFound
	}

	return &game, nil
}

func (s *GameStorage) Save(game *models.Game) error {
	s.lock.Lock()
	defer s.lock.Unlock()

	game.ID = uuid.New().String()
	now := time.Now()
	game.CreatedAt = now
	game.UpdatedAt = now

	s.data[game.ID] = *game

	return nil
}

func (s *GameStorage) UpdateByID(id string, game *models.Game) error {
	s.lock.Lock()
	defer s.lock.Unlock()

	existing, found := s.data[id]
	if !found {
		return ErrNotFound
	}

	game.ID = id
	game.CreatedAt = existing.CreatedAt
	game.UpdatedAt = time.Now()

	s.data[id] = *game

	return nil
}

func (s *GameStorage) DeleteByID(id string) error {
	s.lock.Lock()
	defer s.lock.Unlock()

	if _, found := s.data[id]; !found {
		return ErrNotFound
	}

	delete(s.data, id)

	return nil
}
