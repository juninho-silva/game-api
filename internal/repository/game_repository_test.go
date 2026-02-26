package repository

import (
	"testing"

	"game-api/models"

	"github.com/stretchr/testify/assert"
)

func TestGameStorage_FindAll_and_SeededData(t *testing.T) {
	rs := NewGameStorage()
	games, err := rs.FindAll()
	assert.NoError(t, err)
	assert.Len(t, games, 2, "seeded storage should contain two games")
}

func TestGameStorage_FindByID(t *testing.T) {
	rs := NewGameStorage()
	all, _ := rs.FindAll()
	id := all[0].ID

	// existing
	found, err := rs.FindByID(id)
	assert.NoError(t, err)
	assert.Equal(t, id, found.ID)

	// non-existent
	_, err = rs.FindByID("does-not-exist")
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestGameStorage_Save(t *testing.T) {
	rs := NewGameStorage()
	newGame := &models.Game{
		Title:       "Test",
		Genre:       "Test",
		ReleaseYear: 2021,
	}

	err := rs.Save(newGame)
	assert.NoError(t, err)
	assert.NotEmpty(t, newGame.ID)

	got, err := rs.FindByID(newGame.ID)
	assert.NoError(t, err)
	assert.Equal(t, "Test", got.Title)
}

func TestGameStorage_UpdateByID(t *testing.T) {
	rs := NewGameStorage()
	all, _ := rs.FindAll()
	id := all[0].ID

	update := &models.Game{
		Title: "Updated",
	}

	err := rs.UpdateByID(id, update)
	assert.NoError(t, err)

	got, _ := rs.FindByID(id)
	assert.Equal(t, "Updated", got.Title)

	// update nonexistent
	err = rs.UpdateByID("none", update)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestGameStorage_DeleteByID(t *testing.T) {
	rs := NewGameStorage()
	all, _ := rs.FindAll()
	id := all[0].ID

	err := rs.DeleteByID(id)
	assert.NoError(t, err)

	_, err = rs.FindByID(id)
	assert.ErrorIs(t, err, ErrNotFound)

	err = rs.DeleteByID("none")
	assert.ErrorIs(t, err, ErrNotFound)
}
