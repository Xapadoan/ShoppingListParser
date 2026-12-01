package env

import (
	"github.com/joho/godotenv"
)

func LoadEnv(filename string) error {
	return godotenv.Load(filename)
}
