package domain

import (
	ing "github.com/Xapadoan/shplsprsr/ingredient/domain"
)

type IGetRecipe = func(id string) (*Recipe, *RecipeError)

type FindRecipesParams struct {
	Ids []string
}
type IFindRecipe func(params *FindRecipesParams) []*Recipe

type CreateRecipeParams struct {
	Name                 string
	NumberOfPeopleEating int
	Ingredients          []*ing.IngredientQuantity
	Steps                []string
}
type ICreateRecipe func(params *CreateRecipeParams) (*Recipe, error)
