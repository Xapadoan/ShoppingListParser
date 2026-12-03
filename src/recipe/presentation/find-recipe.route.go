package presentation

import (
	log "github.com/Xapadoan/shplsprsr/logger"
	dom "github.com/Xapadoan/shplsprsr/recipe/domain"
	srv "github.com/Xapadoan/shplsprsr/server"
	shd "github.com/Xapadoan/shplsprsr/shared"
)

type FindRecipeHandler struct {
	findRecipe dom.IFindRecipe
	logger     log.ILogger
}

func NewFindRecipesHandler(findRecipe dom.IFindRecipe, logger log.ILogger) *FindRecipeHandler {
	return &FindRecipeHandler{findRecipe, logger}
}

func (h *FindRecipeHandler) HandleFindRequest(req *srv.RouteRequest, res *srv.RouteResponse) *srv.ServerError {
	params, err := h.parseBody(req.Body)
	if err != nil {
		h.logger.Debug("Bad body")
		return &srv.ServerError{Code: srv.BadRequest}
	}

	recipes, err := h.findRecipe(params)
	if err != nil {
		h.logger.Error(err, "Failed to find recipes")
		return &srv.ServerError{Code: srv.Internal}
	}

	jsonRecipes, err := RecipePreviewsAsJsonBody(recipes)
	if err != nil {
		h.logger.Error(err, "Failed to marshal body")
		return &srv.ServerError{Code: srv.Internal}
	}

	res.Status = srv.Ok
	res.Body = jsonRecipes

	return nil
}

func (h *FindRecipeHandler) parseBody(body string) (*dom.FindRecipesParams, error) {
	defaultPagination := &shd.Pagination{Page: 0, PageSize: 100}
	// Mock for now
	filters := &dom.FindRecipesFilter{Ids: []uint64{1, 3, 4}}
	return &dom.FindRecipesParams{Filters: filters, Pagination: defaultPagination}, nil
}
