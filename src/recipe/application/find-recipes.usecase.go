package application

import (
	log "github.com/Xapadoan/shplsprsr/logger"

	dom "github.com/Xapadoan/shplsprsr/recipe/domain"
)

type FindRecipesUseCase struct {
	logger     log.ILogger
	findRecipe dom.IFindRecipe
}

func NewFindRecipesUseCase(logger log.ILogger, findRecipe dom.IFindRecipe) *FindRecipesUseCase {
	return &FindRecipesUseCase{logger, findRecipe}
}

func (u *FindRecipesUseCase) Exec(params *dom.FindRecipesParams) []*dom.Recipe {
	recipes := u.findRecipe(params)
	return recipes
}
