package config

import "os"

type Config struct {
	AppEnv      string
	AppPort     string
	MongoURI    string
	MongoDBName string
	RabbitMQURL string
}

func Load() Config {
	return Config{
		AppEnv:      getEnv("APP_ENV", "development"),
		AppPort:     getEnv("APP_PORT", "8080"),
		MongoURI:    getEnv("MONGO_URI", "mongodb://root:root@localhost:27017/orders?authSource=admin"),
		MongoDBName: getEnv("MONGO_DATABASE", "orders"),
		RabbitMQURL: getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
