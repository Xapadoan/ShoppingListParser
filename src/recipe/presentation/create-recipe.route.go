package presentation

import (
	"encoding/json"

	ing "github.com/Xapadoan/shplsprsr/ingredient"
	log "github.com/Xapadoan/shplsprsr/logger"
	srv "github.com/Xapadoan/shplsprsr/server"

	app "github.com/Xapadoan/shplsprsr/recipe/application"
	dom "github.com/Xapadoan/shplsprsr/recipe/domain"
)

type CreateRecipeHandler struct {
	parseIngredient ing.IParseIngredientQuantity
	createRecipe    dom.ICreateRecipe
	logger          log.ILogger
}

func NewCreateRecipeHandler(
	parseIngredient ing.IParseIngredientQuantity,
	createRecipe dom.ICreateRecipe,
	logger log.ILogger,
) *CreateRecipeHandler {
	return &CreateRecipeHandler{parseIngredient, createRecipe, logger}
}

func (h *CreateRecipeHandler) HandleCreateRequest(req *srv.RouteRequest, res *srv.RouteResponse) *srv.ServerError {
	params, err := h.parseCreateRecipeParams(req.Body)
	if err != nil {
		h.logger.Debug("Bad Body:\n", req.Body, "\nParsing failed:\n", err.Error())
		return &srv.ServerError{Code: srv.BadRequest}
	}

	recipe, err := h.createRecipe(params)
	if err != nil {
		h.logger.Error(err, "Failed to create recipe")
		return &srv.ServerError{Code: srv.Internal}
	}

	json, err := RecipeAsJsonBody(recipe)
	if err != nil {
		h.logger.Error(err, "Marshal JSON failed")
		return &srv.ServerError{Code: srv.Internal}
	}

	res.Status = srv.Created
	res.Body = json

	return nil
}

type requestBody struct {
	Name                 string
	NumberOfPeopleEating uint8
	Ingredients          []string
	Steps                []string
}

func (h *CreateRecipeHandler) parseCreateRecipeParams(body string) (*app.CreateRecipeParams, error) {
	var parsedBody requestBody
	err := json.Unmarshal([]byte(body), &parsedBody)
	if err != nil {
		return nil, err
	}

	ingredients := []*ing.IngredientQuantity{}
	for _, str := range parsedBody.Ingredients {
		ingredient, err := h.parseIngredient(str)
		if err != nil {
			h.logger.Error(err, "Failed to parse ingredient", str)
			return nil, err
		}

		ingredients = append(ingredients, ingredient)
	}

	params := app.CreateRecipeParams{
		Name:                 parsedBody.Name,
		NumberOfPeopleEating: int(parsedBody.NumberOfPeopleEating),
		Ingredients:          ingredients,
		Steps:                parsedBody.Steps,
	}
	return &params, nil
}
