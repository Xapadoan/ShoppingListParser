package application

import (
	"strconv"

	log "github.com/Xapadoan/shplsprsr/logger"
	rcp "github.com/Xapadoan/shplsprsr/recipe"

	dom "github.com/Xapadoan/shplsprsr/shopping-list/domain"
)

type CreateShoppingListParams = []*struct {
	RecipeIds            []uint64
	NumberOfPeopleEating uint8
}

type CreateShoppingListUsecase struct {
	recipeGateway rcp.IRecipeGateway
	logger        log.ILogger
}

func NewCreateShoppingListUsecase(recipeGateway rcp.IRecipeGateway, logger log.ILogger) *CreateShoppingListUsecase {
	return &CreateShoppingListUsecase{recipeGateway, logger}
}

func (u *CreateShoppingListUsecase) Exec(params *CreateShoppingListParams) (*dom.ShoppingList, error) {
	list := &dom.ShoppingList{}

	for _, mealConfig := range *params {
		for _, recipeId := range mealConfig.RecipeIds {
			recipe, err := u.recipeGateway.GetRecipe(recipeId)
			if err != nil {
				u.logger.Error(err, "Failed to get recipe with id", strconv.FormatUint(recipeId, 10))
				return nil, err
			}

			recipe.AdaptQuantity(mealConfig.NumberOfPeopleEating)
			list.AddRecipeIngredients(recipe)
		}
	}

	return list, nil
}
