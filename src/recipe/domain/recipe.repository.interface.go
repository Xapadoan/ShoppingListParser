package domain

import (
	ing "github.com/Xapadoan/shplsprsr/ingredient/domain"
	srd "github.com/Xapadoan/shplsprsr/shared"
)

type IGetFileRecipe = func(filename string) (*Recipe, error)
type IGetRecipe = func(id uint64) (*Recipe, error)

type FindRecipesFilter struct {
	Ids []uint64
}
type FindRecipesParams struct {
	Filters    *FindRecipesFilter
	Pagination *srd.Pagination
}
type IFindRecipe func(params *FindRecipesParams) ([]*RecipePreview, error)

type CreateRecipeParams struct {
	Name                 string
	NumberOfPeopleEating int
	Ingredients          []*ing.IngredientQuantity
	Steps                []string
}
type ICreateRecipe func(params *CreateRecipeParams) (*Recipe, error)
