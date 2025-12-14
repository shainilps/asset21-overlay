package main

import (
	"context"
	"encoding/hex"
	"log"

	"github.com/bsv-blockchain/go-overlay-services/pkg/core/asset21"
	"github.com/bsv-blockchain/go-overlay-services/pkg/core/engine"
	"github.com/bsv-blockchain/go-overlay-services/pkg/server"
	"github.com/bsv-blockchain/go-overlay-services/pkg/server/config"
	"github.com/bsv-blockchain/go-overlay-services/pkg/storage/mongodb"
	primitives "github.com/bsv-blockchain/go-sdk/primitives/ec"
	"github.com/spf13/viper"
)

func main() {

	cfg, err := config.LoadFromPath("app-config.yaml", "OVERLAY")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mongoURI := viper.GetString("mongo.uri")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}

	mongoStorage, err := mongodb.NewMongoStorage(ctx, mongoURI)
	if err != nil {
		log.Fatalf("Failed to initialize MongoDB storage: %v", err)
	}
	defer func() {
		if err := mongoStorage.Close(ctx); err != nil {
			log.Printf("Error closing MongoDB connection: %v\n", err)
		} else {
			log.Println("MongoDB connection closed.")
		}
	}()
	log.Println("MongoDB storage initialized and connected.")

	asset21TopicStorage, err := asset21.NewAsset21Storage(ctx, mongoURI)
	if err != nil {
		log.Fatalf("Failed to initialize Asset21 storage: %v", err)
	}
	defer func() {
		if err := asset21TopicStorage.Close(ctx); err != nil {
			log.Printf("Error closing Asset21 storage: %v\n", err)
		}
	}()
	log.Println("Asset21 storage initialized.")

	topics, err := asset21TopicStorage.GetAllTokenRecords(ctx)
	if err != nil {
		log.Printf("failed to get the topic managers: %v", err)
	}

	lookupServices := make(map[string]engine.LookupService)
	topicmanagers := make(map[string]engine.TopicManager)

	privkey, err := primitives.PrivateKeyFromWif(cfg.Wif)
	if err != nil {
		log.Fatal("wif error:", err)
	}

	for _, topic := range topics {
		lookupServices[topic.AssetID] = engine.NewAsset21LookupService(mongoStorage, topic.AssetID)
		topicmanagers[topic.AssetID] = engine.NewAsset21TopicManager(hex.EncodeToString(privkey.PubKey().Compressed()), "asset-21", "transfer", topic.Symbol, topic.GenesisTxID)
	}

	engineCfg := engine.Engine{
		Storage:             mongoStorage,
		ChainTracker:        nil,
		Managers:            topicmanagers,
		LookupServices:      lookupServices,
		Asset21TopicStorage: asset21TopicStorage,
		OverlayPrivateKey:   privkey,
	}

	eng := engine.NewEngine(&engineCfg)

	s := server.New(
		server.WithEngine(eng),
		server.WithConfig(cfg),
		server.WithAsset21TopicStorage(asset21TopicStorage),
	)
	log.Printf("Starting server on %s\n", s.SocketAddr())
	if err := s.ListenAndServe(ctx); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
