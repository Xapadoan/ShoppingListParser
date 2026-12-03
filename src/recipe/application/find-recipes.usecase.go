package application

import (
	log "github.com/Xapadoan/shplsprsr/logger"

	dom "github.com/Xapadoan/shplsprsr/recipe/domain"
)

type FindRecipesUseCase struct {
	findRecipe dom.IFindRecipe
	logger     log.ILogger
}

func NewFindRecipesUseCase(findRecipe dom.IFindRecipe, logger log.ILogger) *FindRecipesUseCase {
	return &FindRecipesUseCase{findRecipe, logger}
}

func (u *FindRecipesUseCase) Exec(params *dom.FindRecipesParams) ([]*dom.RecipePreview, error) {
	recipes, err := u.findRecipe(params)
	if err != nil {
		u.logger.Error(err, "Failed to find recipes")
		return nil, err
	}
	return recipes, nil
}
