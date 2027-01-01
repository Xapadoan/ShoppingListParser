package application

import (
	log "github.com/Xapadoan/shplsprsr/logger"

	dom "github.com/Xapadoan/shplsprsr/recipe/domain"
)

type CreateRecipeParams = dom.CreateRecipeParams

type CreateRecipeUsecase struct {
	createRecipe dom.ICreateRecipe
	logger       log.ILogger
}

func NewCreateRecipeUsecase(createRecipe dom.ICreateRecipe, logger log.ILogger) *CreateRecipeUsecase {
	return &CreateRecipeUsecase{createRecipe, logger}
}

func (u *CreateRecipeUsecase) Exec(params *dom.CreateRecipeParams) (*dom.Recipe, error) {
	recipe, err := u.createRecipe(params)
	if err != nil {
		u.logger.Error(err, "Failed to create recipe")
		return nil, err
	}

	return recipe, nil
}
