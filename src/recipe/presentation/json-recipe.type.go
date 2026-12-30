package presentation

import (
	"encoding/json"

	ing "github.com/Xapadoan/shplsprsr/ingredient"

	dom "github.com/Xapadoan/shplsprsr/recipe/domain"
)

type recipeModel struct {
	Id          uint64
	Name        string
	Quantity    uint8
	Ingredients []ing.IngredientQuantity
	Steps       []string
}

func RecipeAsJsonBody(r *dom.Recipe) ([]byte, error) {
	var ingredients []ing.IngredientQuantity
	for _, i := range r.Ingredients() {
		ingredients = append(ingredients, ing.IngredientQuantity{Name: i.Name, Amount: i.Amount, Unit: i.Unit})
	}

	jsonRecipeBody, jsonRecipeError := json.Marshal(recipeModel{
		r.Id(),
		r.Name(),
		r.NumberOfPeopleEating(),
		ingredients,
		r.Steps(),
	})

	if jsonRecipeError != nil {
		return nil, jsonRecipeError
	}

	return jsonRecipeBody, nil
}

type RecipePreviewModel struct {
	Id   uint64
	Name string
}

func RecipePreviewsAsJsonBody(r []*dom.RecipePreview) ([]byte, error) {
	copy := make([]RecipePreviewModel, len(r))
	for i, p := range r {
		copy[i] = RecipePreviewModel{Id: p.Id(), Name: p.Name()}
	}
	jsonArray, err := json.Marshal(struct{ Recipes []RecipePreviewModel }{Recipes: copy})
	if err != nil {
		return nil, err
	}

	return jsonArray, err
}
