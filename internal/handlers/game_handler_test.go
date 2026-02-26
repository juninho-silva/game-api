package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"game-api/internal/repository"
	"game-api/internal/services"
	"game-api/models"
	"game-api/pkg/apiresponse"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupRouterWithRepo(repo repository.GameRepository) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	svc := services.NewGameService(repo)
	h := NewGameHandler(svc)

	r.GET("/games", h.ListGames)
	r.GET("/games/:id", h.GetGameByID)
	r.POST("/games", h.AddGame)
	r.PUT("/games/:id", h.ModifyGame)
	r.DELETE("/games/:id", h.RemoveGame)
	return r
}

func TestGameHandler_ListGames(t *testing.T) {
	repo := repository.NewGameStorage()
	r := setupRouterWithRepo(repo)

	req := httptest.NewRequest(http.MethodGet, "/games", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var resp apiresponse.APIResponse
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.True(t, resp.OK)
	assert.Len(t, resp.Payload.([]interface{}), 2) // two seeded games
}

func TestGameHandler_GetGameByID(t *testing.T) {
	repo := repository.NewGameStorage()
	all, _ := repo.FindAll()
	id := all[0].ID
	r := setupRouterWithRepo(repo)

	// existing
	req := httptest.NewRequest(http.MethodGet, "/games/"+id, nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	// not found
	req = httptest.NewRequest(http.MethodGet, "/games/notset", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestGameHandler_AddGame(t *testing.T) {
	repo := repository.NewGameStorage()
	r := setupRouterWithRepo(repo)

	valid := models.GameCreateDTO{Title: "x", Genre: "g", ReleaseYear: 2001}
	b, _ := json.Marshal(valid)
	req := httptest.NewRequest(http.MethodPost, "/games", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusCreated, rec.Code)

	// invalid body (malformed JSON)
	req = httptest.NewRequest(http.MethodPost, "/games", bytes.NewReader([]byte(`{"title":`)))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestGameHandler_UpdateDeleteScenarios(t *testing.T) {
	repo := repository.NewGameStorage()
	r := setupRouterWithRepo(repo)

	all, _ := repo.FindAll()
	id := all[0].ID

	// update valid
	upd := models.GameUpdateDTO{Title: "changed"}
	b, _ := json.Marshal(upd)
	req := httptest.NewRequest(http.MethodPut, "/games/"+id, bytes.NewReader(b))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	// invalid update payload (release year too low)
	req = httptest.NewRequest(http.MethodPut, "/games/"+id, bytes.NewReader([]byte(`{"release_year":100}`)))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	// delete existing
	req = httptest.NewRequest(http.MethodDelete, "/games/"+id, nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	// delete not found
	req = httptest.NewRequest(http.MethodDelete, "/games/notexists", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}
