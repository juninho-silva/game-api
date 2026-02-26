package services

import (
	"errors"
	"testing"

	"game-api/models"

	"github.com/stretchr/testify/assert"
)

var ErrNotFound = errors.New("not found")

// simple stub repository we can configure to return errors or data
type stubRepo struct {
	games map[string]models.Game
	err   error
}

func (s *stubRepo) FindAll() ([]models.Game, error) {
	if s.err != nil {
		return nil, s.err
	}
	result := make([]models.Game, 0, len(s.games))
	for _, g := range s.games {
		result = append(result, g)
	}
	return result, nil
}
func (s *stubRepo) FindByID(id string) (*models.Game, error) {
	if s.err != nil {
		return nil, s.err
	}
	g, ok := s.games[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &g, nil
}
func (s *stubRepo) Save(game *models.Game) error {
	if s.err != nil {
		return s.err
	}
	game.ID = "saved-id"
	s.games[game.ID] = *game
	return nil
}
func (s *stubRepo) UpdateByID(id string, game *models.Game) error {
	if s.err != nil {
		return s.err
	}
	if _, ok := s.games[id]; !ok {
		return ErrNotFound
	}
	game.ID = id
	s.games[id] = *game
	return nil
}
func (s *stubRepo) DeleteByID(id string) error {
	if s.err != nil {
		return s.err
	}
	if _, ok := s.games[id]; !ok {
		return ErrNotFound
	}
	delete(s.games, id)
	return nil
}

func makeServiceWithData() (*GameService, *stubRepo) {
	repo := &stubRepo{games: make(map[string]models.Game)}
	repo.games["1"] = models.Game{ID: "1", Title: "foo"}
	return NewGameService(repo), repo
}

func TestGetAllGames(t *testing.T) {
	svc, _ := makeServiceWithData()
	games, err := svc.GetAllGames()
	assert.NoError(t, err)
	assert.Len(t, games, 1)
}

func TestGetGameByID(t *testing.T) {
	svc, _ := makeServiceWithData()
	g, err := svc.GetGameByID("1")
	assert.NoError(t, err)
	assert.Equal(t, "1", g.ID)

	_, err = svc.GetGameByID("bad")
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestCreateGame(t *testing.T) {
	svc, repo := makeServiceWithData()
	dto := &models.GameCreateDTO{Title: "new", Genre: "g", ReleaseYear: 2000}
	g, err := svc.CreateGame(dto)
	assert.NoError(t, err)
	assert.Equal(t, "new", g.Title)
	assert.Equal(t, "saved-id", g.ID)
	// ensure repo stored it
	stored, _ := repo.FindByID("saved-id")
	assert.Equal(t, "new", stored.Title)
}

func TestUpdateGame(t *testing.T) {
	svc, repo := makeServiceWithData()
	// update existing
	dto := &models.GameUpdateDTO{Title: "bar"}
	updated, err := svc.UpdateGame("1", dto)
	assert.NoError(t, err)
	assert.Equal(t, "bar", updated.Title)
	// repository also has change
	stored, _ := repo.FindByID("1")
	assert.Equal(t, "bar", stored.Title)

	// update not exist
	_, err = svc.UpdateGame("no", dto)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestDeleteGame(t *testing.T) {
	svc, repo := makeServiceWithData()
	err := svc.DeleteGame("1")
	assert.NoError(t, err)
	_, err = repo.FindByID("1")
	assert.ErrorIs(t, err, ErrNotFound)

	err = svc.DeleteGame("no")
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestService_PropagatesRepoErrors(t *testing.T) {
	errorRepo := &stubRepo{err: errors.New("whatever")}
	svc := NewGameService(errorRepo)

	_, err := svc.GetAllGames()
	assert.EqualError(t, err, "whatever")
	_, err = svc.GetGameByID("x")
	assert.EqualError(t, err, "whatever")
	dto := &models.GameCreateDTO{Title: "x", Genre: "g", ReleaseYear: 2000}
	_, err = svc.CreateGame(dto)
	assert.EqualError(t, err, "whatever")
	err = svc.DeleteGame("x")
	assert.EqualError(t, err, "whatever")
	_, err = svc.UpdateGame("x", &models.GameUpdateDTO{})
	assert.EqualError(t, err, "whatever")
}
