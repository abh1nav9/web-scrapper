package main

import (
	"bufio"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"web-scrapper/internal/api"
	"web-scrapper/internal/storage"
)

const (
	defaultMongoDBName = "scraper_db"
	defaultPort        = "8080"
)

func main() {
	loadDotEnv(".env")

	mongoURI := firstNonEmpty(os.Getenv("MONGODB_URI"), os.Getenv("MONGODB_URL"))
	if mongoURI == "" {
		log.Fatal("missing MongoDB URI: set MONGODB_URI or MONGODB_URL")
	}

	if hasUnescapedAtInCredentials(mongoURI) {
		log.Fatal("MongoDB URI has an unescaped '@' in credentials. Encode special characters (for example: '@' -> '%40').")
	}

	dbName := firstNonEmpty(os.Getenv("MONGODB_DB"), os.Getenv("MONGODB_DATABASE"), defaultMongoDBName)

	mongoStorage, err := storage.NewMongoStorage(mongoURI, dbName)
	if err != nil {
		log.Fatal("MongoDB connection failed:", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = mongoStorage.Client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("MongoDB ping failed:", err)
	}

	log.Println("MongoDB connected")

	mux := http.NewServeMux()
	api.RegisterRoutes(mux)

	addr := ":" + firstNonEmpty(os.Getenv("PORT"), defaultPort)
	log.Println("server listening on", addr)

	if err := http.ListenAndServe(addr, mux); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal("server failed:", err)
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func loadDotEnv(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}

		if _, exists := os.LookupEnv(key); exists {
			continue
		}

		value = strings.TrimSpace(value)
		value = strings.Trim(value, "\"'")
		_ = os.Setenv(key, value)
	}

	if err := scanner.Err(); err != nil {
		log.Printf("failed reading %s: %v", path, err)
	}
}

func hasUnescapedAtInCredentials(uri string) bool {
	schemeSeparatorIndex := strings.Index(uri, "://")
	if schemeSeparatorIndex == -1 {
		return false
	}

	hostAndCredentials := uri[schemeSeparatorIndex+3:]
	if slashIndex := strings.Index(hostAndCredentials, "/"); slashIndex != -1 {
		hostAndCredentials = hostAndCredentials[:slashIndex]
	}

	return strings.Count(hostAndCredentials, "@") > 1
}
