package config

import "os"

type Config struct {
	MongoURI        string
	MongoDB         string
	MongoCollection string
	KafkaBroker     string
	KafkaTopic      string
	HttpPort        string
}

func Load() *Config {
	return &Config{
		MongoURI:        getEnv("MONGO_URI"),
		MongoDB:         getEnv("MONGO_DB"),
		MongoCollection: getEnv("MONGO_COLLECTION"),
		KafkaBroker:     getEnv("KAFKA_BROKER"),
		KafkaTopic:      getEnv("KAFKA_TOPIC"),
		HttpPort:        getEnv("HTTP_PORT"),
	}
}

func getEnv(key string) string {
	val, _ := os.LookupEnv(key)
	return val
}
