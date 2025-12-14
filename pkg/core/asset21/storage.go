package asset21

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/bsv-blockchain/go-overlay-services/pkg/core/engine"
)

const (
	tokenRecordsCollection = "token_records"
	mongoTimeout           = 10 * time.Second
)

// Asset21Storage handles asset21 specific storage operations
type Asset21Storage struct {
	client                 *mongo.Client
	database               *mongo.Database
	tokenRecordsCollection *mongo.Collection
}

// NewAsset21Storage creates a new Asset21Storage instance
func NewAsset21Storage(ctx context.Context, mongoURI string) (*Asset21Storage, error) {
	clientOptions := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	ctxTimeout, cancel := context.WithTimeout(ctx, mongoTimeout)
	defer cancel()
	err = client.Ping(ctxTimeout, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	db := client.Database("asset21_overlay") // Same DB
	tokenRecordsColl := db.Collection(tokenRecordsCollection)

	// Create indexes
	_, err = tokenRecordsColl.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "asset_id", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create index on token_records: %w", err)
	}

	return &Asset21Storage{
		client:                 client,
		database:               db,
		tokenRecordsCollection: tokenRecordsColl,
	}, nil
}

// Close disconnects the MongoDB client
func (as *Asset21Storage) Close(ctx context.Context) error {
	if as.client == nil {
		return nil
	}
	return as.client.Disconnect(ctx)
}

// InsertTokenRecord inserts a new token record
func (as *Asset21Storage) InsertTokenRecord(ctx context.Context, record *engine.TokenRecord) error {
	_, err := as.tokenRecordsCollection.InsertOne(ctx, record)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil // Already exists
		}
		return fmt.Errorf("failed to insert token record: %w", err)
	}
	return nil
}

// GetTokenRecord retrieves a token record by assetID
func (as *Asset21Storage) GetTokenRecord(ctx context.Context, assetID string) (*engine.TokenRecord, error) {
	var record engine.TokenRecord
	err := as.tokenRecordsCollection.FindOne(ctx, bson.M{"asset_id": assetID}).Decode(&record)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("token record not found")
		}
		return nil, fmt.Errorf("failed to get token record: %w", err)
	}
	return &record, nil
}

// GetAllTokenRecords retrieves all token records
func (as *Asset21Storage) GetAllTokenRecords(ctx context.Context) ([]*engine.TokenRecord, error) {
	cursor, err := as.tokenRecordsCollection.Find(ctx, bson.M{})
	if err != nil {
		return nil, fmt.Errorf("failed to find token records: %w", err)
	}
	defer cursor.Close(ctx)

	var records []*engine.TokenRecord
	for cursor.Next(ctx) {
		var record engine.TokenRecord
		if err := cursor.Decode(&record); err != nil {
			return nil, fmt.Errorf("failed to decode token record: %w", err)
		}
		records = append(records, &record)
	}
	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %w", err)
	}
	return records, nil
}

// UpdateTokenRecord updates a token record
func (as *Asset21Storage) UpdateTokenRecord(ctx context.Context, record *engine.TokenRecord) error {
	filter := bson.M{"asset_id": record.AssetID}
	update := bson.M{"$set": bson.M{
		"minter_hex":       record.MinterHex,
		"current_supply":   record.CurrentSupply,
		"approver_pub_key": record.ApproverPubKey,
	}}
	_, err := as.tokenRecordsCollection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update token record: %w", err)
	}
	return nil
}
