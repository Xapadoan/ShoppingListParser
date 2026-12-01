-- +goose Up
CREATE TABLE IF NOT EXISTS recipe (
  id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(255),
  number_of_people_eating TINYINT NOT NULL
);
CREATE TABLE IF NOT EXISTS recipe_ingredient (
  id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  recipe_id INT UNSIGNED NOT NULL,
  amount DECIMAL(7,2) UNSIGNED NOT NULL,
  name VARCHAR(50) NOT NULL,
  unit ENUM('Gram', 'Unit', 'Cas', 'Cac', 'Milliliter', 'Unknown') NOT NULL,
  CONSTRAINT fk_recipe_ingredient_recipe_id FOREIGN KEY (recipe_id) REFERENCES recipe(id)
);
CREATE TABLE IF NOT EXISTS recipe_step (
  id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  recipe_id INT UNSIGNED NOT NULL,
  text TEXT NOT NULL,
  CONSTRAINT fk_recipe_step_recipe_id FOREIGN KEY (recipe_id) REFERENCES recipe(id)
);

-- +goose Down
DROP TABLE recipe_ingredient;
DROP TABLE recipe_step;
DROP TABLE recipe;
