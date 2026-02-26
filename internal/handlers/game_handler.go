package handlers

import (
	"errors"
	"game-api/internal/repository"
	"game-api/internal/services"
	"game-api/models"
	"game-api/pkg/apiresponse"
	"net/http"

	"github.com/gin-gonic/gin"
)

type GameHandler struct {
	service *services.GameService
}

func NewGameHandler(svc *services.GameService) *GameHandler {
	return &GameHandler{service: svc}
}

func (h *GameHandler) ListGames(c *gin.Context) {
	games, err := h.service.GetAllGames()
	if err != nil {
		apiresponse.SendError(c, http.StatusInternalServerError, "Unable to fetch games", err)
		return
	}

	apiresponse.SendSuccess(c, http.StatusOK, "Games retrieved", games)
}

func (h *GameHandler) GetGameByID(c *gin.Context) {
	gameID := c.Param("id")

	game, err := h.service.GetGameByID(gameID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			apiresponse.SendError(c, http.StatusNotFound, "Game not found", err)
			return
		}
		apiresponse.SendError(c, http.StatusInternalServerError, "Error retrieving game", err)
		return
	}

	apiresponse.SendSuccess(c, http.StatusOK, "Game found", game)
}

func (h *GameHandler) AddGame(c *gin.Context) {
	var dto models.GameCreateDTO

	if err := c.ShouldBindJSON(&dto); err != nil {
		apiresponse.SendError(c, http.StatusBadRequest, "Invalid input", err)
		return
	}

	game, err := h.service.CreateGame(&dto)
	if err != nil {
		apiresponse.SendError(c, http.StatusInternalServerError, "Failed to create game", err)
		return
	}

	apiresponse.SendSuccess(c, http.StatusCreated, "Game created", game)
}

func (h *GameHandler) ModifyGame(c *gin.Context) {
	gameID := c.Param("id")

	var dto models.GameUpdateDTO

	if err := c.ShouldBindJSON(&dto); err != nil {
		apiresponse.SendError(c, http.StatusBadRequest, "Invalid input", err)
		return
	}

	game, err := h.service.UpdateGame(gameID, &dto)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			apiresponse.SendError(c, http.StatusNotFound, "Game not found", err)
			return
		}
		apiresponse.SendError(c, http.StatusInternalServerError, "Update failed", err)
		return
	}

	apiresponse.SendSuccess(c, http.StatusOK, "Game updated", game)
}

func (h *GameHandler) RemoveGame(c *gin.Context) {
	gameID := c.Param("id")

	err := h.service.DeleteGame(gameID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			apiresponse.SendError(c, http.StatusNotFound, "Game not found", err)
			return
		}
		apiresponse.SendError(c, http.StatusInternalServerError, "Deletion failed", err)
		return
	}

	apiresponse.SendSuccess(c, http.StatusOK, "Game deleted", nil)
}
