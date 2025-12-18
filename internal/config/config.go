package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoDB  MongoDBConfig
	JWT      JWTConfig
	Server   ServerConfig
	Firebase FirebaseConfig
	Upload   UploadConfig
}

type MongoDBConfig struct {
	URI    string
	DBName string
}

type JWTConfig struct {
	SecretKey       string
	ExpirationHours int
}

type ServerConfig struct {
	Port    string
	GinMode string
}

type FirebaseConfig struct {
	CredentialsPath string
	StorageBucket   string
}

type UploadConfig struct {
	MaxUploadSize     int64
	UploadFolder      string
	AllowedExtensions []string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	expirationHours, _ := strconv.Atoi(getEnv("JWT_EXPIRATION_HOURS", "24"))
	maxUploadSize, _ := strconv.ParseInt(getEnv("MAX_UPLOAD_SIZE", "16777216"), 10, 64)

	return &Config{
		MongoDB: MongoDBConfig{
			URI:    getEnv("MONGODB_URI", "mongodb://localhost:27017"),
			DBName: getEnv("DB_NAME", "redesocial"),
		},
		JWT: JWTConfig{
			SecretKey:       getEnv("JWT_SECRET_KEY", "your_secret_key"),
			ExpirationHours: expirationHours,
		},
		Server: ServerConfig{
			Port:    getEnv("PORT", "8080"),
			GinMode: getEnv("GIN_MODE", "debug"),
		},
		Firebase: FirebaseConfig{
			CredentialsPath: getEnv("FIREBASE_CREDENTIALS_PATH", "./config/quokka-credentials.json"),
			StorageBucket:   getEnv("FIREBASE_STORAGE_BUCKET", "quokka-3fca5.appspot.com"),
		},
		Upload: UploadConfig{
			MaxUploadSize:     maxUploadSize,
			UploadFolder:      getEnv("UPLOAD_FOLDER", "./uploads"),
			AllowedExtensions: []string{"jpg", "jpeg", "png"},
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
