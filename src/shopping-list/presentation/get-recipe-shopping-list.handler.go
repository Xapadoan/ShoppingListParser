package presentation

import (
	"encoding/json"
	"strconv"

	rcp "github.com/Xapadoan/shplsprsr/recipe"
	app "github.com/Xapadoan/shplsprsr/shopping-list/application"

	log "github.com/Xapadoan/shplsprsr/logger"
	srv "github.com/Xapadoan/shplsprsr/server"
)

type CreateShoppingListHttpHandler struct {
	logger        log.ILogger
	useCase       app.CreateShoppingListUsecase
	recipeGateway rcp.IRecipeGateway
}

func NewCreateShoppingListHttpHandler(
	logger log.ILogger,
	useCase *app.CreateShoppingListUsecase,
	recipeGateway rcp.IRecipeGateway,
) *CreateShoppingListHttpHandler {
	return &CreateShoppingListHttpHandler{logger, *useCase, recipeGateway}
}

func (h *CreateShoppingListHttpHandler) HandleGetRecipeShoppingList(req *srv.RouteRequest, res *srv.RouteResponse) *srv.ServerError {
	body, bodyErr := h.parseBody(req.Body)
	if bodyErr != nil {
		h.logger.Debug("Bad Body:", bodyErr.Error())
		return &srv.ServerError{Code: srv.BadRequest}
	}

	list, listErr := h.useCase.Exec(body)
	if listErr != nil {
		h.logger.Warn("Failed to create shopping list")
		return &srv.ServerError{Code: srv.Internal}
	}

	json, jsonErr := json.Marshal(list)
	if jsonErr != nil {
		h.logger.Warn("Failed to Marshal JSON:\n", jsonErr.Error())
		return &srv.ServerError{Code: srv.Internal}
	}

	res.Status = srv.Ok
	res.Body = json

	return nil
}

type CreateShoppingListOldParams []*struct {
	RecipeIds            []string
	NumberOfPeopleEating uint8
}

func (h *CreateShoppingListHttpHandler) parseBody(body string) (*app.CreateShoppingListParams, error) {
	var params app.CreateShoppingListParams
	newJSONErr := json.Unmarshal([]byte(body), &params)
	if newJSONErr == nil {
		return &params, nil
	}

	var newParams app.CreateShoppingListParams
	var oldParams CreateShoppingListOldParams
	oldJSONErr := json.Unmarshal([]byte(body), &oldParams)
	if oldJSONErr != nil {
		return nil, oldJSONErr
	}

	for _, p := range oldParams {
		ids := []uint64{}
		for _, id := range p.RecipeIds {
			asUint, err := strconv.ParseUint(id, 10, 64)
			if err != nil {
				return nil, err
			}

			ids = append(ids, asUint)
		}

		newParams = append(newParams, &struct {
			RecipeIds            []uint64
			NumberOfPeopleEating uint8
		}{RecipeIds: ids, NumberOfPeopleEating: p.NumberOfPeopleEating})
	}

	return &newParams, nil
}
