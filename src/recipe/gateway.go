package recipe

import (
	"database/sql"
	"strings"

	app "github.com/Xapadoan/shplsprsr/recipe/application"
	infra "github.com/Xapadoan/shplsprsr/recipe/infrastructure"
	pres "github.com/Xapadoan/shplsprsr/recipe/presentation"

	ing "github.com/Xapadoan/shplsprsr/ingredient"
	log "github.com/Xapadoan/shplsprsr/logger"
	srv "github.com/Xapadoan/shplsprsr/server"
)

type RecipeGateway struct {
	ingredientGateway ing.IIngredientGateway
	db                *sql.DB
	logger            log.ILogger
}

func NewRecipeGateway(ingredientGateway ing.IIngredientGateway, db *sql.DB, logger log.ILogger) *RecipeGateway {
	return &RecipeGateway{ingredientGateway, db, logger}
}

func (g *RecipeGateway) GetRecipe(id uint64) (*Recipe, error) {
	repo := infra.NewSQLRecipeRepository(g.db, g.logger)
	useCase := app.NewGetRecipeUseCase(repo.Get, g.logger)

	return useCase.Exec(id)
}

func (g *RecipeGateway) RegisterRoutes(server srv.IServeHttp) {
	getHandler := pres.NewGetRecipeHandler(g.logger, g.GetRecipe)
	server.RegisterRoute(srv.Route{
		Method: srv.GET,
		Path:   "/recipe/{id}",
		ParseURL: func(url string, req *srv.RouteRequest) *srv.ServerError {
			words := strings.Split(url, "/")
			req.Params = append(req.Params, words[2])

			return nil
		},
		HandleRequest: getHandler.HandleGetRecipe,
	})

	repo := infra.NewSQLRecipeRepository(g.db, g.logger)

	findUsecase := app.NewFindRecipesUseCase(repo.Find, g.logger)
	findHandler := pres.NewFindRecipesHandler(findUsecase.Exec, g.logger)
	server.RegisterRoute(srv.Route{
		Method: srv.GET,
		Path:   "/recipe",
		ParseURL: func(url string, req *srv.RouteRequest) *srv.ServerError {
			return nil
		},
		HandleRequest: findHandler.HandleFindRequest,
	})

	createUsecase := app.NewCreateRecipeUsecase(repo.Create, g.logger)
	createHandler := pres.NewCreateRecipeHandler(
		g.ingredientGateway.ParseIngredientQuantity,
		createUsecase.Exec,
		g.logger,
	)
	server.RegisterRoute(srv.Route{
		Method: srv.POST,
		Path:   "/recipe",
		ParseURL: func(url string, req *srv.RouteRequest) *srv.ServerError {
			return nil
		},
		HandleRequest: createHandler.HandleCreateRequest,
	})
}
