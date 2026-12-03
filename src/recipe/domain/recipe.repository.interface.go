package domain

import (
	ing "github.com/Xapadoan/shplsprsr/ingredient/domain"
)

type IGetFileRecipe = func(filename string) (*Recipe, error)
type IGetRecipe = func(id uint64) (*Recipe, error)

type FindRecipesParams struct {
	Ids []uint64
}
type IFindRecipe func(params *FindRecipesParams) []*Recipe

type CreateRecipeParams struct {
	Name                 string
	NumberOfPeopleEating int
	Ingredients          []*ing.IngredientQuantity
	Steps                []string
}
type ICreateRecipe func(params *CreateRecipeParams) (*Recipe, error)
