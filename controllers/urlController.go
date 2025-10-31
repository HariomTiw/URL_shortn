package controllers

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"urlshortner/models"
)

var collection *mongo.Collection

// connectDB connects to MongoDB Atlas
func connectDB() *mongo.Database {
	clientOptions := options.Client().ApplyURI(os.Getenv("MONGO_URI"))
	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatal(err)
	}
	err = client.Ping(context.TODO(), nil)
	if err != nil {
		log.Fatal("❌ Could not connect to MongoDB Atlas:", err)
	}
	fmt.Println("✅ Connected to MongoDB Atlas")

	db := client.Database(os.Getenv("DB_NAME"))
	collection = db.Collection("urls")
	return db
}

// generateShortID creates a random short string
func generateShortID() string {
	b := make([]byte, 4)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

// ShortenURL handles POST /shorten
func ShortenURL(c *fiber.Ctx) error {
	var req models.URLData
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	shortID := generateShortID()
	newURL := models.URLData{
		OriginalURL: req.OriginalURL,
		ShortURL:    shortID,
		CreatedAt:   time.Now(),
	}

	_, err := collection.InsertOne(context.TODO(), newURL)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database insert failed"})
	}

	return c.Status(201).JSON(fiber.Map{
		"short_url": fmt.Sprintf("http://localhost:%s/%s", os.Getenv("PORT"), shortID),
	})
}

// RedirectURL handles GET /:shortID
func RedirectURL(c *fiber.Ctx) error {
	shortID := c.Params("shortID")

	var result models.URLData
	err := collection.FindOne(context.TODO(), bson.M{"short_url": shortID}).Decode(&result)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "URL not found"})
	}

	return c.Redirect(result.OriginalURL, fiber.StatusMovedPermanently)
}

// Init initializes DB connection
func Init() {
	connectDB()
}
