package mongodb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/bsv-blockchain/go-sdk/chainhash"
	"github.com/bsv-blockchain/go-sdk/overlay"
	"github.com/bsv-blockchain/go-sdk/script"
	"github.com/bsv-blockchain/go-sdk/transaction"
	"github.com/bsv-blockchain/go-overlay-services/pkg/core/engine"
	"github.com/bsv-blockchain/go-overlay-services/pkg/core/gasp"
)

const (
	databaseName   = "asset21_overlay"
	outputsCollection = "outputs"
	appliedTransactionsCollection = "applied_transactions"
	lastInteractionsCollection = "last_interactions"
	// Timeout for MongoDB operations
	mongoTimeout = 10 * time.Second
)

// MongoOutpoint represents a transaction outpoint for MongoDB storage.
type MongoOutpoint struct {
	Txid []byte `bson:"txid"`
	Index uint32 `bson:"index"`
}

// toMongoOutpoint converts a transaction.Outpoint to MongoOutpoint.
func toMongoOutpoint(op *transaction.Outpoint) MongoOutpoint {
	return MongoOutpoint{
		Txid: op.Txid.CloneBytes(),
		Index: op.Index,
	}
}

// fromMongoOutpoint converts a MongoOutpoint to transaction.Outpoint.
func fromMongoOutpoint(mop MongoOutpoint) *transaction.Outpoint {
	txid, _ := chainhash.NewHash(mop.Txid) // txid is *chainhash.Hash
	return &transaction.Outpoint{
		Txid:  *txid, // Dereference the pointer here
		Index: mop.Index,
	}
}

// MongoOutput represents an engine.Output for MongoDB storage.
type MongoOutput struct {
	// We use Outpoint.String() as the _id for unique identification,
	// though we also store Outpoint as a sub-document for querying.
	ID                     string           `bson:"_id,omitempty"` 
	Outpoint               MongoOutpoint    `bson:"outpoint"`
	Topic                  string           `bson:"topic"`
	Script                 []byte           `bson:"script"` // Stored as raw bytes
	Satoshis               uint64           `bson:"satoshis"`
	Spent                  bool             `bson:"spent"`
	OutputsConsumed        []MongoOutpoint  `bson:"outputsConsumed"`
	ConsumedBy             []MongoOutpoint  `bson:"consumedBy"`
	BlockHeight            uint32           `bson:"blockHeight"`
	BlockIdx               uint64           `bson:"blockIdx"`
	Score                  float64          `bson:"score"`
	Beef                   []byte           `bson:"beef"`
	AncillaryTxids         [][]byte         `bson:"ancillaryTxids"` // Stored as raw bytes
	AncillaryBeef          []byte           `bson:"ancillaryBeef"`
	Asset21Inscription     *gasp.Asset21Inscription `bson:"asset21Inscription,omitempty"` // Sub-document, omitempty if nil
}

// fromEngineOutput converts an engine.Output to MongoOutput.
func fromEngineOutput(out *engine.Output) MongoOutput {
	mopConsumed := make([]MongoOutpoint, len(out.OutputsConsumed))
	for i, op := range out.OutputsConsumed {
		mopConsumed[i] = toMongoOutpoint(op)
	}
	mopConsumedBy := make([]MongoOutpoint, len(out.ConsumedBy))
	for i, op := range out.ConsumedBy {
		mopConsumedBy[i] = toMongoOutpoint(op)
	}
	ancillaryTxids := make([][]byte, len(out.AncillaryTxids))
	for i, txid := range out.AncillaryTxids {
		ancillaryTxids[i] = txid.CloneBytes()
	}

	return MongoOutput{
		ID:              out.Outpoint.String(),
		Outpoint:        toMongoOutpoint(&out.Outpoint),
		Topic:           out.Topic,
		Script:          *out.Script, // Dereference to store []byte
		Satoshis:        out.Satoshis,
		Spent:           out.Spent,
		OutputsConsumed: mopConsumed,
		ConsumedBy:      mopConsumedBy,
		BlockHeight:     out.BlockHeight,
		BlockIdx:        out.BlockIdx,
		Score:           out.Score,
		Beef:            out.Beef,
		AncillaryTxids:  ancillaryTxids,
		AncillaryBeef:   out.AncillaryBeef,
		Asset21Inscription: out.Asset21Inscription,
	}
}

// toEngineOutput converts a MongoOutput to engine.Output.
func toEngineOutput(mop MongoOutput) *engine.Output {
	outpoint := fromMongoOutpoint(mop.Outpoint)
	scriptObj := script.Script(mop.Script) // Convert []byte back to script.Script
	
	outputsConsumed := make([]*transaction.Outpoint, len(mop.OutputsConsumed))
	for i, mopc := range mop.OutputsConsumed {
		outputsConsumed[i] = fromMongoOutpoint(mopc)
	}
	consumedBy := make([]*transaction.Outpoint, len(mop.ConsumedBy))
	for i, mopc := range mop.ConsumedBy {
		consumedBy[i] = fromMongoOutpoint(mopc)
	}
	ancillaryTxids := make([]*chainhash.Hash, len(mop.AncillaryTxids))
	for i, txidBytes := range mop.AncillaryTxids {
		txid, _ := chainhash.NewHash(txidBytes)
		ancillaryTxids[i] = txid
	}

	return &engine.Output{
		Outpoint:        *outpoint,
		Topic:           mop.Topic,
		Script:          &scriptObj, // Take address of the script.Script
		Satoshis:        mop.Satoshis,
		Spent:           mop.Spent,
		OutputsConsumed: outputsConsumed,
		ConsumedBy:      consumedBy,
		BlockHeight:     mop.BlockHeight,
		BlockIdx:        mop.BlockIdx,
		Score:           mop.Score,
		Beef:            mop.Beef,
		AncillaryTxids:  ancillaryTxids,
		AncillaryBeef:   mop.AncillaryBeef,
		Asset21Inscription: mop.Asset21Inscription,
	}
}

// MongoStorage implements the engine.Storage interface for MongoDB.
type MongoStorage struct {
	client     *mongo.Client
	database   *mongo.Database
	outputsCollection *mongo.Collection
	appliedTransactionsCollection *mongo.Collection
	lastInteractionsCollection *mongo.Collection
}

// NewMongoStorage creates a new MongoStorage instance and connects to MongoDB.
func NewMongoStorage(ctx context.Context, mongoURI string) (*MongoStorage, error) {
	clientOptions := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Ping the primary to verify connection
	ctxTimeout, cancel := context.WithTimeout(ctx, mongoTimeout)
	defer cancel()
	err = client.Ping(ctxTimeout, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	db := client.Database(databaseName)
	outputsColl := db.Collection(outputsCollection)
	appliedTxColl := db.Collection(appliedTransactionsCollection)
	lastInteractionsColl := db.Collection(lastInteractionsCollection)


	// Create unique index on outpoint and topic for outputs
	outputsIndexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "outpoint.txid", Value: 1}, {Key: "outpoint.index", Value: 1}, {Key: "topic", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	_, err = outputsColl.Indexes().CreateOne(ctx, outputsIndexModel)
	if err != nil {
		return nil, fmt.Errorf("failed to create unique index on outputs collection: %w", err)
	}

	// Create unique index for applied transactions
	appliedTxIndexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "txid", Value: 1}, {Key: "topic", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	_, err = appliedTxColl.Indexes().CreateOne(ctx, appliedTxIndexModel)
	if err != nil {
		return nil, fmt.Errorf("failed to create unique index on applied_transactions collection: %w", err)
	}

	// Create unique index for last interactions
	lastInteractionIndexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "host", Value: 1}, {Key: "topic", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	_, err = lastInteractionsColl.Indexes().CreateOne(ctx, lastInteractionIndexModel)
	if err != nil {
		return nil, fmt.Errorf("failed to create unique index on last_interactions collection: %w", err)
	}


	return &MongoStorage{
		client: client,
		database: db,
		outputsCollection: outputsColl,
		appliedTransactionsCollection: appliedTxColl,
		lastInteractionsCollection: lastInteractionsColl,
	}, nil
}

// Close disconnects the MongoDB client.
func (ms *MongoStorage) Close(ctx context.Context) error {
	if ms.client == nil {
		return nil
	}
	return ms.client.Disconnect(ctx)
}


// InsertOutput adds a new output to storage
func (ms *MongoStorage) InsertOutput(ctx context.Context, utxo *engine.Output) error {
	mop := fromEngineOutput(utxo)
	_, err := ms.outputsCollection.InsertOne(ctx, mop)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil // Already exists, treat as success for idempotency
		}
		return fmt.Errorf("failed to insert output: %w", err)
	}
	return nil
}

// FindOutput finds an output from storage
func (ms *MongoStorage) FindOutput(ctx context.Context, outpoint *transaction.Outpoint, topic *string, spent *bool, includeBEEF bool) (*engine.Output, error) {
	filter := bson.M{
		"outpoint": toMongoOutpoint(outpoint),
	}
	if topic != nil {
		filter["topic"] = *topic
	}
	if spent != nil {
		filter["spent"] = *spent
	}

	var mop MongoOutput
	err := ms.outputsCollection.FindOne(ctx, filter).Decode(&mop)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, engine.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find output: %w", err)
	}
	return toEngineOutput(mop), nil
}

// FindOutputs finds multiple outputs from storage
func (ms *MongoStorage) FindOutputs(ctx context.Context, outpoints []*transaction.Outpoint, topic string, spent *bool, includeBEEF bool) ([]*engine.Output, error) {
	mongoOutpoints := make([]MongoOutpoint, len(outpoints))
	for i, op := range outpoints {
		mongoOutpoints[i] = toMongoOutpoint(op)
	}

	filter := bson.M{
		"outpoint": bson.M{"$in": mongoOutpoints},
		"topic":    topic,
	}
	if spent != nil {
		filter["spent"] = *spent
	}

	cursor, err := ms.outputsCollection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to find outputs: %w", err)
	}
	defer cursor.Close(ctx)

	var mongoOutputs []MongoOutput
	if err = cursor.All(ctx, &mongoOutputs); err != nil {
		return nil, fmt.Errorf("failed to decode outputs: %w", err)
	}

	outputs := make([]*engine.Output, len(mongoOutputs))
	for i, mop := range mongoOutputs {
		outputs[i] = toEngineOutput(mop)
	}
	return outputs, nil
}

// FindOutputsForTransaction finds outputs with a matching transaction ID from storage
func (ms *MongoStorage) FindOutputsForTransaction(ctx context.Context, txid *chainhash.Hash, includeBEEF bool) ([]*engine.Output, error) {
	filter := bson.M{
		"outpoint.txid": txid.CloneBytes(),
	}

	cursor, err := ms.outputsCollection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to find outputs for transaction: %w", err)
	}
	defer cursor.Close(ctx)

	var mongoOutputs []MongoOutput
	if err = cursor.All(ctx, &mongoOutputs); err != nil {
		return nil, fmt.Errorf("failed to decode outputs for transaction: %w", err)
	}

	outputs := make([]*engine.Output, len(mongoOutputs))
	for i, mop := range mongoOutputs {
		outputs[i] = toEngineOutput(mop)
	}
	return outputs, nil
}

// FindUTXOsForTopic finds current UTXOs that have been admitted into a given topic
func (ms *MongoStorage) FindUTXOsForTopic(ctx context.Context, topic string, since float64, limit uint32, includeBEEF bool) ([]*engine.Output, error) {
	filter := bson.M{
		"topic": topic,
		"spent": false,
		"score": bson.M{"$gt": since},
	}
	findOptions := options.Find().SetSort(bson.D{{Key: "score", Value: 1}}).SetLimit(int64(limit))

	cursor, err := ms.outputsCollection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to find UTXOs for topic: %w", err)
	}
	defer cursor.Close(ctx)

	var mongoOutputs []MongoOutput
	if err = cursor.All(ctx, &mongoOutputs); err != nil {
		return nil, fmt.Errorf("failed to decode UTXOs for topic: %w", err)
	}

	outputs := make([]*engine.Output, len(mongoOutputs))
	for i, mop := range mongoOutputs {
		outputs[i] = toEngineOutput(mop)
	}
	return outputs, nil
}

// DeleteOutput deletes an output from storage
func (ms *MongoStorage) DeleteOutput(ctx context.Context, outpoint *transaction.Outpoint, topic string) error {
	filter := bson.M{
		"outpoint": toMongoOutpoint(outpoint),
		"topic":    topic,
	}
	_, err := ms.outputsCollection.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to delete output: %w", err)
	}
	return nil
}

// MarkUTXOsAsSpent updates UTXOs as spent
func (ms *MongoStorage) MarkUTXOsAsSpent(ctx context.Context, outpoints []*transaction.Outpoint, topic string, spendTxid *chainhash.Hash) error {
	mongoOutpoints := make([]MongoOutpoint, len(outpoints))
	for i, op := range outpoints {
		mongoOutpoints[i] = toMongoOutpoint(op)
	}

	filter := bson.M{
		"outpoint": bson.M{"$in": mongoOutpoints},
		"topic":    topic,
		"spent":    false, // Only mark unspent UTXOs
	}
	update := bson.M{
		"$set": bson.M{
			"spent": true,
			"spentBy": spendTxid.CloneBytes(),
		},
	}
	_, err := ms.outputsCollection.UpdateMany(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to mark UTXOs as spent: %w", err)
	}
	return nil
}

// UpdateConsumedBy updates which outputs are consumed by this output
func (ms *MongoStorage) UpdateConsumedBy(ctx context.Context, outpoint *transaction.Outpoint, topic string, consumedBy []*transaction.Outpoint) error {
	mongoConsumedBy := make([]MongoOutpoint, len(consumedBy))
	for i, op := range consumedBy {
		mongoConsumedBy[i] = toMongoOutpoint(op)
	}

	filter := bson.M{
		"outpoint": toMongoOutpoint(outpoint),
		"topic":    topic,
	}
	update := bson.M{
		"$set": bson.M{"consumedBy": mongoConsumedBy},
	}
	_, err := ms.outputsCollection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update consumedBy: %w", err)
	}
	return nil
}

// UpdateTransactionBEEF updates the beef data for a transaction
func (ms *MongoStorage) UpdateTransactionBEEF(ctx context.Context, txid *chainhash.Hash, beef []byte) error {
	// This method updates BEEF for all outputs belonging to a specific transaction.
	// Since we embed BEEF in each output, we need to update all matching outputs.
	filter := bson.M{
		"outpoint.txid": txid.CloneBytes(),
	}
	update := bson.M{
		"$set": bson.M{"beef": beef},
	}
	_, err := ms.outputsCollection.UpdateMany(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update transaction BEEF: %w", err)
	}
	return nil
}

// UpdateOutputBlockHeight updates the block height on an output
func (ms *MongoStorage) UpdateOutputBlockHeight(ctx context.Context, outpoint *transaction.Outpoint, topic string, blockHeight uint32, blockIndex uint64, ancillaryBeef []byte) error {
	filter := bson.M{
		"outpoint": toMongoOutpoint(outpoint),
		"topic":    topic,
	}
	update := bson.M{
		"$set": bson.M{
			"blockHeight":   blockHeight,
			"blockIdx":      blockIndex,
			"ancillaryBeef": ancillaryBeef,
		},
	}
	_, err := ms.outputsCollection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update output block height: %w", err)
	}
	return nil
}

// InsertAppliedTransaction inserts record of the applied transaction
func (ms *MongoStorage) InsertAppliedTransaction(ctx context.Context, tx *overlay.AppliedTransaction) error {
	doc := bson.M{
		"_id":   fmt.Sprintf("%s_%s", tx.Txid.String(), tx.Topic), // Unique ID for applied transactions
		"txid":  tx.Txid.CloneBytes(),
		"topic": tx.Topic,
	}
	_, err := ms.appliedTransactionsCollection.InsertOne(ctx, doc)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil // Already exists, treat as success for idempotency
		}
		return fmt.Errorf("failed to insert applied transaction: %w", err)
	}
	return nil
}

// DoesAppliedTransactionExist checks if a duplicate transaction exists
func (ms *MongoStorage) DoesAppliedTransactionExist(ctx context.Context, tx *overlay.AppliedTransaction) (bool, error) {
	filter := bson.M{
		"_id": fmt.Sprintf("%s_%s", tx.Txid.String(), tx.Topic),
	}
	count, err := ms.appliedTransactionsCollection.CountDocuments(ctx, filter)
	if err != nil {
		return false, fmt.Errorf("failed to check for applied transaction existence: %w", err)
	}
	return count > 0, nil
}

// UpdateLastInteraction updates the last interaction score for a given host and topic
func (ms *MongoStorage) UpdateLastInteraction(ctx context.Context, host, topic string, since float64) error {
	filter := bson.M{
		"host":  host,
		"topic": topic,
	}
	update := bson.M{
		"$set": bson.M{"score": since},
	}
	upsert := true
	_, err := ms.lastInteractionsCollection.UpdateOne(ctx, filter, update, options.Update().SetUpsert(upsert))
	if err != nil {
		return fmt.Errorf("failed to update last interaction: %w", err)
	}
	return nil
}

// GetLastInteraction retrieves the last interaction score for a given host and topic
func (ms *MongoStorage) GetLastInteraction(ctx context.Context, host, topic string) (float64, error) {
	filter := bson.M{
		"host": host,
		"topic": topic,
	}
	var result struct {
		Score float64 `bson:"score"`
	}
	err := ms.lastInteractionsCollection.FindOne(ctx, filter).Decode(&result)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return 0, nil // No record, return 0
		}
		return 0, fmt.Errorf("failed to get last interaction: %w", err)
	}
	return result.Score, nil
}
