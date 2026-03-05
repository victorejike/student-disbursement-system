package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	// App Config
	AppName string
	AppEnv  string
	AppPort string

	// Database Config
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// Redis Config
	RedisHost     string
	RedisPort     string
	RedisPassword string
	RedisDB       int

	// JWT Config
	JWTSecret      string
	JWTExpiryHours int

	// Payment Gateway
	PaystackSecretKey    string
	PaystackPublicKey    string
	FlutterwaveSecretKey string
	BankTransferAPIKey   string

	// Email Config
	SendGridAPIKey string
	FromEmail      string

	// SMS Config
	TwilioAccountSID  string
	TwilioAuthToken   string
	TwilioPhoneNumber string

	// Security
	RateLimitPerMinute int
	EncryptionKey      string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		// App Config
		AppName: getEnv("APP_NAME", "StudentDisbursementSystem"),
		AppEnv:  getEnv("APP_ENV", "development"),
		AppPort: getEnv("APP_PORT", "8080"),

		// Database Config
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "student_disbursement_db"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		// Redis Config
		RedisHost:     getEnv("REDIS_HOST", "localhost"),
		RedisPort:     getEnv("REDIS_PORT", "6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnvAsInt("REDIS_DB", 0),

		// JWT Config
		JWTSecret:      getEnv("JWT_SECRET", "default-secret-key-change-me"),
		JWTExpiryHours: getEnvAsInt("JWT_EXPIRY_HOURS", 24),

		// Payment Gateway
		PaystackSecretKey:    getEnv("PAYSTACK_SECRET_KEY", ""),
		PaystackPublicKey:    getEnv("PAYSTACK_PUBLIC_KEY", ""),
		FlutterwaveSecretKey: getEnv("FLUTTERWAVE_SECRET_KEY", ""),
		BankTransferAPIKey:   getEnv("BANK_TRANSFER_API_KEY", ""),

		// Email Config
		SendGridAPIKey: getEnv("SENDGRID_API_KEY", ""),
		FromEmail:      getEnv("FROM_EMAIL", "noreply@studentdisbursement.com"),

		// SMS Config
		TwilioAccountSID:  getEnv("TWILIO_ACCOUNT_SID", ""),
		TwilioAuthToken:   getEnv("TWILIO_AUTH_TOKEN", ""),
		TwilioPhoneNumber: getEnv("TWILIO_PHONE_NUMBER", ""),

		// Security
		RateLimitPerMinute: getEnvAsInt("RATE_LIMIT_PER_MINUTE", 100),
		EncryptionKey:      getEnv("ENCRYPTION_KEY", "default-encryption-key-32-bytes-long!"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
