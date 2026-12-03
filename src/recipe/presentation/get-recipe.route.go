package presentation

import (
	"strconv"

	dom "github.com/Xapadoan/shplsprsr/recipe/domain"

	log "github.com/Xapadoan/shplsprsr/logger"
	srv "github.com/Xapadoan/shplsprsr/server/domain"
)

type GetRecipeHandler struct {
	logger    log.ILogger
	getRecipe dom.IGetRecipe
}

func NewGetRecipeHandler(logger log.ILogger, getRecipe dom.IGetRecipe) *GetRecipeHandler {
	return &GetRecipeHandler{logger, getRecipe}
}

func (h *GetRecipeHandler) HandleGetRecipe(req *srv.RouteRequest, res *srv.RouteResponse) *srv.ServerError {
	if len(req.Params) != 1 {
		return &srv.ServerError{Code: srv.BadRequest}
	}
	recipeId, err := strconv.ParseUint(req.Params[0], 10, 64)
	if err != nil {
		h.logger.Warn(req.Params[0], "is not a valid uint64")
		return &srv.ServerError{Code: srv.BadRequest}
	}

	recipe, getErr := h.getRecipe(recipeId)
	if getErr != nil {
		h.logger.Warn("Failed to get recipe with id", req.Params[0], ":\n", getErr.Error())
		return &srv.ServerError{Code: srv.Internal}
	}

	jsonRecipe, jsonRecipeError := RecipeAsJsonBody(recipe)
	if jsonRecipeError != nil {
		h.logger.Warn("Marshal JSON Failed: ", jsonRecipeError.Error())
		return &srv.ServerError{Code: srv.Internal}
	}

	res.Status = srv.Ok
	res.Body = jsonRecipe

	return nil
}
