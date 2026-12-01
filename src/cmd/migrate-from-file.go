package cmd

import (
	"os"

	db "github.com/Xapadoan/shplsprsr/database"
	ing "github.com/Xapadoan/shplsprsr/ingredient"
	log "github.com/Xapadoan/shplsprsr/logger"

	app "github.com/Xapadoan/shplsprsr/recipe/application"
	infra "github.com/Xapadoan/shplsprsr/recipe/infrastructure"
)

func RunMigration() {
	filename := os.Args[1]
	loggerGateway := &log.LoggerGateway{}
	logger := loggerGateway.NewLogger("migrate-from-file")

	ingredientGateway := ing.NewIngredientGateway(logger)
	fileRepository := infra.NewFileRecipeRepository("../assets/recipes", ingredientGateway.ParseIngredientQuantity, logger)

	db, err := db.GetDB()
	if err != nil {
		logger.Error(err, "Failed to get DB")
		os.Exit(1)
	}
	sqlRepository := infra.NewSQLRecipeRepository(db, logger)
	usecase := app.NewMigrateFileRecipeUsecase(fileRepository.Get, sqlRepository.Create, logger)

	_, err = usecase.Exec(filename)
	if err != nil {
		logger.Error(err, "Failed to migrate recipe")
		os.Exit(1)
	}

	os.Exit(0)
}
