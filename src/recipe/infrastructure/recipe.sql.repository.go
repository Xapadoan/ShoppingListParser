package infrastructure

import (
	"database/sql"

	ing "github.com/Xapadoan/shplsprsr/ingredient"
	log "github.com/Xapadoan/shplsprsr/logger"
	dom "github.com/Xapadoan/shplsprsr/recipe/domain"
)

type SQLRecipeRepository struct {
	db     *sql.DB
	logger log.ILogger
}

type recipeIngredientRow struct {
	Id       uint64
	RecipeId uint64
	Amount   uint16
	Name     string
	Unit     string
}

type recipeStepRow struct {
	RecipeId uint64
	Text     string
}

type recipeRow struct {
	Id                   uint64
	Name                 string
	NumberOfPeopleEating uint16
	Ingredients          []*recipeIngredientRow
	Steps                []*string
}

func NewSQLRecipeRepository(db *sql.DB, logger log.ILogger) *SQLRecipeRepository {
	return &SQLRecipeRepository{db, logger}
}

func (repo *SQLRecipeRepository) Create(params *dom.CreateRecipeParams) (*dom.Recipe, error) {
	repo.logger.Debug("Creating recipe with name:", params.Name)
	tx, txErr := repo.db.Begin()
	if txErr != nil {
		repo.logger.Error(txErr, "Failed to begin transaction")
		return nil, dom.NewRecipeError(dom.Internal, "Failed to begin transaction")
	}
	defer tx.Rollback()

	insertRecipe, insertRecipeErr := tx.Exec("INSERT INTO recipe (name, number_of_people_eating) VALUES (?, ?)", params.Name, params.NumberOfPeopleEating)
	if insertRecipeErr != nil {
		repo.logger.Error(insertRecipeErr, "Failed to insert recipe")
		return nil, dom.NewRecipeError(dom.Internal, "Failed to insert recipe")
	}
	recipeId, insertIdErr := insertRecipe.LastInsertId()
	if insertIdErr != nil {
		repo.logger.Error(insertIdErr, "Failed to get last insert id")
		return nil, dom.NewRecipeError(dom.Internal, "Failed to get last insert id")
	}

	for _, step := range params.Steps {
		if _, err := tx.Exec("INSERT INTO recipe_step (recipe_id, text) VALUES (?, ?)", recipeId, step); err != nil {
			repo.logger.Error(err, "Failed to insert recipe step")
			return nil, dom.NewRecipeError(dom.Internal, "Failed to insert recipe step")
		}
	}

	for _, ingredient := range params.Ingredients {
		_, err := tx.Exec(`
			INSERT INTO recipe_ingredient (recipe_id, amount, name, unit)
			VALUES (?, ?, ?, ?);
			`, recipeId, ingredient.Amount, ingredient.Name, repo.sqlEnum(ingredient.Unit))
		if err != nil {
			repo.logger.Error(err, "Failed to insert recipe ingredient")
			return nil, dom.NewRecipeError(dom.Internal, "Failed to insert recipe ingredient")
		}
	}

	if err := tx.Commit(); err != nil {
		repo.logger.Error(err, "Failed to commit transaction")
		return nil, dom.NewRecipeError(dom.Internal, "Failed to commit transaction")
	}

	repo.logger.Debug("OK")
	return dom.NewRecipe(uint64(recipeId), params.Name, uint8(params.NumberOfPeopleEating), params.Ingredients, params.Steps), nil
}

func (repo *SQLRecipeRepository) sqlEnum(unit ing.Unit) string {
	switch unit {
	case ing.Unit_Cac:
		return "Cac"
	case ing.Unit_Cas:
		return "Cas"
	case ing.Unit_Gram:
		return "Gram"
	case ing.Unit_Milliliter:
		return "Milliliter"
	case ing.Unit_Unit:
		return "Unit"
	default:
		return "Unknown"
	}
}
