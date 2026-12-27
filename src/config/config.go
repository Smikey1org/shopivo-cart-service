
package config

import "os"

type Config struct {
    Port              string
    MongoURI          string
    MongoDatabase     string
    ProductServiceURL string
    AuthServiceURL    string
}

func Load() Config {
    return Config{
        Port:              get("PORT", "5003"),
        MongoURI:          getRequired("MONGO_URI"),
        MongoDatabase:     get("MONGO_DATABASE", "shopivo_cart"),
        ProductServiceURL: get("PRODUCT_SERVICE_URL", "http://shopivo-product:5002"),
        AuthServiceURL:    get("AUTH_SERVICE_URL", "http://shopivo-auth:5001"),
    }
}

func get(key, fallback string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return fallback
}

func getRequired(key string) string {
    value := os.Getenv(key)
    if value == "" {
        panic("required environment variable is missing: " + key)
    }
    return value
}
