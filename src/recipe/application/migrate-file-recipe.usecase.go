package application

import (
	log "github.com/Xapadoan/shplsprsr/logger"

	dom "github.com/Xapadoan/shplsprsr/recipe/domain"
)

type MigrateFileRecipeUsecase struct {
	getRecipe    dom.IGetFileRecipe
	createRecipe dom.ICreateRecipe
	logger       log.ILogger
}

func NewMigrateFileRecipeUsecase(getRecipe dom.IGetFileRecipe, createRecipe dom.ICreateRecipe, logger log.ILogger) *MigrateFileRecipeUsecase {
	return &MigrateFileRecipeUsecase{getRecipe, createRecipe, logger}
}

func (u *MigrateFileRecipeUsecase) Exec(filename string) (*dom.Recipe, error) {
	u.logger.Debug("Migrating recipe", filename)
	recipe, getErr := u.getRecipe(filename)
	if getErr != nil {
		u.logger.Error(getErr, "Failed to get recipe")
		return nil, dom.NewRecipeError(dom.FetchFailed, "Failed to create recipe")
	}
	_, createErr := u.createRecipe(&dom.CreateRecipeParams{
		Name:                 recipe.Name(),
		NumberOfPeopleEating: int(recipe.NumberOfPeopleEating()),
		Ingredients:          recipe.Ingredients(),
		Steps:                recipe.Steps(),
	})
	if createErr != nil {
		u.logger.Error(createErr, "Failed to create recipe")
		return nil, dom.NewRecipeError(dom.CreateFailed, "Failed to create recipe")
	}

	return recipe, nil
}
