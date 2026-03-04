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

// ListGames godoc
// @Summary      List all games
// @Description  Returns all games registered in the system
// @Tags         games
// @Produce      json
// @Success      200  {array}   models.Game
// @Failure      500  {object}  apiresponse.ErrorResponse
// @Router       /games [get]
func (h *GameHandler) ListGames(c *gin.Context) {
	games, err := h.service.GetAllGames()
	if err != nil {
		apiresponse.SendError(c, http.StatusInternalServerError, "Unable to fetch games", err)
		return
	}

	apiresponse.SendSuccess(c, http.StatusOK, "Games retrieved", games)
}

// GetGameByID godoc
// @Summary      Get a game by ID
// @Description  Returns a single game identified by its ID
// @Tags         games
// @Produce      json
// @Param        id   path      string  true  "Game ID"
// @Success      200  {object}  models.Game
// @Failure      404  {object}  apiresponse.ErrorResponse
// @Failure      500  {object}  apiresponse.ErrorResponse
// @Router       /games/{id} [get]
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

// AddGame godoc
// @Summary      Create a new game
// @Description  Adds a new game to the collection
// @Tags         games
// @Accept       json
// @Produce      json
// @Param        game  body      models.GameCreateDTO  true  "Game payload"
// @Success      201   {object}  models.Game
// @Failure      400   {object}  apiresponse.ErrorResponse
// @Failure      500   {object}  apiresponse.ErrorResponse
// @Router       /games [post]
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

// ModifyGame godoc
// @Summary      Update an existing game
// @Description  Updates game information identified by ID
// @Tags         games
// @Accept       json
// @Produce      json
// @Param        id    path      string                true  "Game ID"
// @Param        game  body      models.GameUpdateDTO  true  "Updated game data"
// @Success      200   {object}  models.Game
// @Failure      400   {object}  apiresponse.ErrorResponse
// @Failure      404   {object}  apiresponse.ErrorResponse
// @Failure      500   {object}  apiresponse.ErrorResponse
// @Router       /games/{id} [put]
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

// RemoveGame godoc
// @Summary      Delete a game
// @Description  Removes a game from the system by ID
// @Tags         games
// @Produce      json
// @Param        id   path      string  true  "Game ID"
// @Success      200  {object}  apiresponse.SuccessResponse
// @Failure      404  {object}  apiresponse.ErrorResponse
// @Failure      500  {object}  apiresponse.ErrorResponse
// @Router       /games/{id} [delete]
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
