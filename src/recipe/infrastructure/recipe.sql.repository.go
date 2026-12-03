package infrastructure

import (
	"database/sql"
	"errors"

	ing "github.com/Xapadoan/shplsprsr/ingredient"
	log "github.com/Xapadoan/shplsprsr/logger"
	dom "github.com/Xapadoan/shplsprsr/recipe/domain"
)

type SQLRecipeRepository struct {
	db     *sql.DB
	logger log.ILogger
}

func NewSQLRecipeRepository(db *sql.DB, logger log.ILogger) *SQLRecipeRepository {
	return &SQLRecipeRepository{db, logger}
}

func (repo *SQLRecipeRepository) Get(recipeId uint64) (*dom.Recipe, error) {
	tx, err := repo.db.Begin()
	if err != nil {
		repo.logger.Error(err, "Failed to begin transaction")
		return nil, err
	}
	defer tx.Rollback()

	recipeRow := tx.QueryRow(`
		SELECT id, name, number_of_people_eating
		FROM recipe
		WHERE id = ?;
	`, recipeId)

	var (
		id                      uint64
		name                    string
		number_of_people_eating uint8
	)
	if err = recipeRow.Scan(&id, &name, &number_of_people_eating); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, dom.NewRecipeError(dom.NotFound, "Recipe not found")
		}
		repo.logger.Error(err, "Failed to scan recipe row")
		return nil, err
	}

	recipeIngredientRows, err := tx.Query(`
		SELECT amount, name, unit
		FROM recipe_ingredient
		WHERE recipe_id = ?;
	`, recipeId)
	if err != nil {
		repo.logger.Error(err, "Failed to read recipe_ingredients")
		return nil, err
	}

	ingredients := []*ing.IngredientQuantity{}
	for recipeIngredientRows.Next() {
		if err = recipeIngredientRows.Err(); err != nil {
			repo.logger.Error(err, "Failed to iterate ingredient rows")
			return nil, err
		}
		var (
			amount float32
			name   string
			unit   string
		)
		if err = recipeIngredientRows.Scan(&amount, &name, &unit); err != nil {
			repo.logger.Error(err, "Failed to scan recipe_ingredient row")
			return nil, err
		}
		ingredients = append(ingredients, &ing.IngredientQuantity{Amount: amount, Name: name, Unit: unitDomainAdapter(unit)})
	}

	steps := []string{}
	recipeStepRows, err := tx.Query(`
		SELECT text
		FROM recipe_step
		WHERE recipe_id = ?;
	`, recipeId)
	if err != nil {
		repo.logger.Error(err, "Failed to read recipe_step")
		return nil, err
	}
	for recipeStepRows.Next() {
		if err = recipeStepRows.Err(); err != nil {
			repo.logger.Error(err, "Failed to iterate step rows")
			return nil, err
		}

		var text string
		if err = recipeStepRows.Scan(&text); err != nil {
			repo.logger.Error(err, "Failed to scan recipe_step row")
			return nil, err
		}
		steps = append(steps, text)
	}

	return dom.NewRecipe(id, name, number_of_people_eating, ingredients, steps), nil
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
			`, recipeId, ingredient.Amount, ingredient.Name, unitSqlAdapter(ingredient.Unit))
		if err != nil {
			repo.logger.Error(err, "Failed to insert recipe ingredient")
			return nil, dom.NewRecipeError(dom.Internal, "Failed to insert recipe ingredient")
		}
	}

	if err := tx.Commit(); err != nil {
		repo.logger.Error(err, "Failed to commit transaction")
		return nil, dom.NewRecipeError(dom.Internal, "Failed to commit transaction")
	}

	return dom.NewRecipe(uint64(recipeId), params.Name, uint8(params.NumberOfPeopleEating), params.Ingredients, params.Steps), nil
}

func (repo *SQLRecipeRepository) Find(params *dom.FindRecipesParams) ([]*dom.RecipePreview, error) {
	tx, err := repo.db.Begin()
	if err != nil {
		repo.logger.Error(err, "Failed to start transaction")
		return nil, err
	}
	defer tx.Rollback()

	stmt, args := buildFindQuery(params)
	rows, err := tx.Query(stmt, args...)
	if err != nil {
		repo.logger.Error(err, "Failed to select recipes previews")
		return nil, err
	}

	recipes := []*dom.RecipePreview{}
	for rows.Next() {
		if err = rows.Err(); err != nil {
			repo.logger.Error(err, "Failed to iterate on recipe rows")
			return nil, err
		}

		var (
			id   uint64
			name string
		)
		if err = rows.Scan(&id, &name); err != nil {
			repo.logger.Error(err, "Failed to scan recipe preview row")
			return nil, err
		}

		recipes = append(recipes, dom.NewRecipePreview(id, name))
	}

	return recipes, nil
}

func buildFindQuery(params *dom.FindRecipesParams) (string, []any) {
	selectStatement := "SELECT id, name FROM recipe"
	limitStatement := " LIMIT ?, ?"
	limitArgs := []any{
		params.Pagination.Page * params.Pagination.PageSize,
		params.Pagination.PageSize,
	}

	totalNumberOfFilters := len(params.Filters.Ids)
	if totalNumberOfFilters == 0 {
		return selectStatement + limitStatement, limitArgs
	}

	// Do the filter logic here
	return selectStatement + limitStatement, limitArgs
}

func unitSqlAdapter(unit ing.Unit) string {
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

func unitDomainAdapter(unit string) ing.Unit {
	switch unit {
	case "Cac":
		return ing.Unit_Cac
	case "Cas":
		return ing.Unit_Cac
	case "Gram":
		return ing.Unit_Gram
	case "Milliliter":
		return ing.Unit_Milliliter
	case "Unit":
		return ing.Unit_Unit
	default:
		return ing.Unit_Undefined
	}
}
