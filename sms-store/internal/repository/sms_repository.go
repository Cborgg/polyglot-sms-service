package repository

import (
	"context"
	"time"

	"github.com/sms-store/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type SmsRepository interface {
	Save(ctx context.Context, sms *model.SmsMessage) error
	FindByUserID(ctx context.Context, userID string) ([]model.SmsMessage, error)
}

type smsRepository struct {
	collection *mongo.Collection
}

func NewSmsRepository(db *mongo.Database) SmsRepository {
	collection := db.Collection("sms_messages")

	// Create indexes
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	indexModel := mongo.IndexModel{
		Keys: bson.D{{Key: "user_id", Value: 1}, {Key: "timestamp", Value: -1}},
	}
	collection.Indexes().CreateOne(ctx, indexModel)

	return &smsRepository{collection: collection}
}

func (r *smsRepository) Save(ctx context.Context, sms *model.SmsMessage) error {
	sms.CreatedAt = time.Now()
	_, err := r.collection.InsertOne(ctx, sms)
	return err
}

func (r *smsRepository) FindByUserID(ctx context.Context, userID string) ([]model.SmsMessage, error) {
	filter := bson.M{"user_id": userID}
	opts := options.Find().SetSort(bson.D{{Key: "timestamp", Value: -1}})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var messages []model.SmsMessage
	if err := cursor.All(ctx, &messages); err != nil {
		return nil, err
	}

	return messages, nil
}
