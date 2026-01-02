package backend

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	dbConn string

	// Access to restricted endpoints
	ApiKey string

	// Access token to Karenai api
	ChallengeAccessToken string

	// Public Karenai challenge endpoint
	ChallengeApi string
}

func LoadConfig() Config {
	godotenv.Overload()
	return Config{
		dbConn:       os.Getenv("DB_CONN"),
		ApiKey:       os.Getenv("API_KEY"),
		ChallengeAccessToken: os.Getenv("CHALLENGE_AUTH_TOKEN"),
		ChallengeApi: os.Getenv("CHALLENGE_API"),
	}
}
