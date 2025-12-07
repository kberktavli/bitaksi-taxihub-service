package repository

import (
	"context"
	"time"

	"shared/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// DriverRepository - sürücülerle ilgili veritabanı işlemlerini yapıyor
type DriverRepository struct {
	collection *mongo.Collection
}

// NewDriverRepository - yeni bir driver repository oluşturuyor
func NewDriverRepository(collection *mongo.Collection) *DriverRepository {
	return &DriverRepository{
		collection: collection,
	}
}

// Create - yeni sürücüyü veritabanına ekliyor
func (r *DriverRepository) Create(ctx context.Context, driver *model.Driver) (*mongo.InsertOneResult, error) {
	driver.CreatedAt = time.Now()
	driver.UpdatedAt = time.Now()
	return r.collection.InsertOne(ctx, driver)
}

// FindByID - ID'ye göre sürücüyü buluyor
func (r *DriverRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Driver, error) {
	var driver model.Driver
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&driver)
	if err != nil {
		return nil, err
	}
	return &driver, nil
}

// FindAll - tüm sürücüleri getiriyor
func (r *DriverRepository) FindAll(ctx context.Context) ([]model.Driver, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var drivers []model.Driver
	if err := cursor.All(ctx, &drivers); err != nil {
		return nil, err
	}
	return drivers, nil
}

// Update - sürücü bilgilerini güncelliyor
func (r *DriverRepository) Update(ctx context.Context, id primitive.ObjectID, update bson.M) (*mongo.UpdateResult, error) {
	update["updatedAt"] = time.Now()
	return r.collection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": update})
}

// UpdateLocation - sadece sürücünün konumunu güncelliyor
func (r *DriverRepository) UpdateLocation(ctx context.Context, id primitive.ObjectID, lat, lon float64) (*mongo.UpdateResult, error) {
	update := bson.M{
		"location":  model.Location{Lat: lat, Lon: lon},
		"updatedAt": time.Now(),
	}
	return r.collection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": update})
}

// Delete - sürücüyü siliyor
func (r *DriverRepository) Delete(ctx context.Context, id primitive.ObjectID) (*mongo.DeleteResult, error) {
	return r.collection.DeleteOne(ctx, bson.M{"_id": id})
}
