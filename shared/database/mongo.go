package database

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoService - MongoDB bağlantısını ve işlemlerini yönetiyor
type MongoService struct {
	client *mongo.Client
	db     *mongo.Database
}

// NewMongoService - yeni bir MongoDB servisi oluşturuyor
func NewMongoService(uri, dbName string) (*MongoService, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}

	// Bağlantının çalıştığından emin olmak için ping atıyoruz
	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	log.Println("Connected to MongoDB!")

	return &MongoService{
		client: client,
		db:     client.Database(dbName),
	}, nil
}

// Disconnect - MongoDB bağlantısını kapatıyor
func (s *MongoService) Disconnect() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return s.client.Disconnect(ctx)
}

// GetCollection - MongoDB'den istediğimiz collection'ı getiriyor
func (s *MongoService) GetCollection(name string) *mongo.Collection {
	return s.db.Collection(name)
}

// HealthCheck - veritabanı bağlantısının ayakta olup olmadığını kontrol ediyor
func (s *MongoService) HealthCheck() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.client.Ping(ctx, nil)
}
