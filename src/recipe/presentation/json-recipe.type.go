package presentation

import (
	"encoding/json"

	dom "github.com/Xapadoan/shplsprsr/recipe/domain"
)

type RecipeModel struct {
	Id          uint64
	Name        string
	Quantity    uint8
	Ingredients []string
	Steps       []string
}

func RecipeAsJsonBody(r *dom.Recipe) ([]byte, error) {
	var ingredientsAsString []string
	for _, i := range r.Ingredients() {
		ingredientAsJson, jsonIngredientErr := json.Marshal(i)
		if jsonIngredientErr != nil {
			return nil, jsonIngredientErr
		}
		ingredientsAsString = append(ingredientsAsString, string(ingredientAsJson))
	}

	jsonRecipeBody, jsonRecipeError := json.Marshal(RecipeModel{
		r.Id(),
		r.Name(),
		r.NumberOfPeopleEating(),
		ingredientsAsString,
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
