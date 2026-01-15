package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sms-store/internal/consumer"
	"github.com/sms-store/internal/handler"
	"github.com/sms-store/internal/repository"
	"github.com/sms-store/internal/service"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// MongoDB connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mongoURI := getEnv("MONGO_URI", "mongodb://localhost:27017")
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer client.Disconnect(context.Background())

	// Test connection
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal("Failed to ping MongoDB:", err)
	}
	log.Println("Connected to MongoDB")

	// Initialize repository and service
	db := client.Database("sms_db")
	repo := repository.NewSmsRepository(db)
	smsService := service.NewSmsService(repo)

	// Start Kafka consumer
	kafkaBrokers := []string{getEnv("KAFKA_BROKERS", "localhost:9092")}
	kafkaTopic := getEnv("KAFKA_TOPIC", "sms-events")
	kafkaGroup := getEnv("KAFKA_GROUP", "sms-store-group")

	consumer := consumer.NewKafkaConsumer(kafkaBrokers, kafkaTopic, kafkaGroup, smsService)
	go func() {
		if err := consumer.Start(); err != nil {
			log.Fatal("Failed to start Kafka consumer:", err)
		}
	}()

	// HTTP Server
	handler := handler.NewSmsHandler(smsService)
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/user/", handler.GetUserMessages)
	mux.HandleFunc("/health", handler.HealthCheck)

	port := getEnv("PORT", "8081")
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	// Start HTTP server
	go func() {
		log.Printf("SMS Store service starting on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server:", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	consumer.Stop()
	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
