package services

import (
	"game-api/internal/repository"
	"game-api/models"
)

type GameService struct {
	repository repository.GameRepository
}

func NewGameService(repo repository.GameRepository) *GameService {
	return &GameService{repository: repo}
}

func (s *GameService) GetAllGames() ([]models.Game, error) {
	return s.repository.FindAll()
}

func (s *GameService) GetGameByID(id string) (*models.Game, error) {
	return s.repository.FindByID(id)
}

func (s *GameService) CreateGame(dto *models.GameCreateDTO) (*models.Game, error) {
	game := &models.Game{
		Title:       dto.Title,
		Genre:       dto.Genre,
		ReleaseYear: dto.ReleaseYear,
		Platform:    dto.Platform,
		Publisher:   dto.Publisher,
	}

	if err := s.repository.Save(game); err != nil {
		return nil, err
	}

	return game, nil
}

func (s *GameService) UpdateGame(id string, dto *models.GameUpdateDTO) (*models.Game, error) {
	current, err := s.repository.FindByID(id)
	if err != nil {
		return nil, err
	}

	if dto.Title != "" {
		current.Title = dto.Title
	}
	if dto.Genre != "" {
		current.Genre = dto.Genre
	}
	if dto.ReleaseYear != 0 {
		current.ReleaseYear = dto.ReleaseYear
	}
	if dto.Platform != "" {
		current.Platform = dto.Platform
	}
	if dto.Publisher != "" {
		current.Publisher = dto.Publisher
	}

	if err := s.repository.UpdateByID(id, current); err != nil {
		return nil, err
	}

	return current, nil
}

func (s *GameService) DeleteGame(id string) error {
	return s.repository.DeleteByID(id)
}
