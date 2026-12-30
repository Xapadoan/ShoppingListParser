package main

import (
	"os"

	db "github.com/Xapadoan/shplsprsr/database"
	"github.com/Xapadoan/shplsprsr/env"
	ing "github.com/Xapadoan/shplsprsr/ingredient"
	log "github.com/Xapadoan/shplsprsr/logger"
	mnu "github.com/Xapadoan/shplsprsr/menu"
	rcp "github.com/Xapadoan/shplsprsr/recipe"
	srv "github.com/Xapadoan/shplsprsr/server"
	shp "github.com/Xapadoan/shplsprsr/shopping-list"
)

func main() {
	env.LoadEnv("../.env")
	runServer()
}

func runServer() {
	loggerGateway := log.LoggerGateway{}

	db, err := db.GetDB()
	if err != nil {
		return
	}
	serverGateway := srv.NewServerGateway(&loggerGateway)
	server := serverGateway.NewHttpServer()

	menuGateway := mnu.NewMenuGateway(loggerGateway.NewLogger("[MenuGateway]"))
	menuGateway.RegisterRoutes(server)

	ingredientGateway := ing.NewIngredientGateway(loggerGateway.NewLogger("[IngredientGateway]"))

	recipeGateway := rcp.NewRecipeGateway(ingredientGateway, db, loggerGateway.NewLogger("[RecipeGateway]"))
	recipeGateway.RegisterRoutes(server)

	shoppingListGateway := shp.NewShoppingListGateway(
		loggerGateway.NewLogger("[ShoppingListGateway]"),
		recipeGateway,
		menuGateway,
	)
	shoppingListGateway.RegisterRoutes(server)

	address := os.Getenv("ADDRESS")
	if len(address) < 1 {
		return
	}
	server.Start(address)
}
