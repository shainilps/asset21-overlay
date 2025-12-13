package main

import (
	"context"
	"log"

	"github.com/bsv-blockchain/go-overlay-services/pkg/core/engine"
	"github.com/bsv-blockchain/go-overlay-services/pkg/server"
	"github.com/bsv-blockchain/go-overlay-services/pkg/server/config"
	"github.com/bsv-blockchain/go-overlay-services/pkg/storage/mongodb"
	"github.com/spf13/viper"
)

// Asset21Config holds configuration for a specific Asset21 token symbol.
type Asset21Config struct {
	ApproverPubKeyHex string `json:"approverPubKeyHex"`
	ExpectedProtocol  string `json:"expectedProtocol"`
	ExpectedOperation string `json:"expectedOperation"`
	ExpectedSymbol    string `json:"expectedSymbol"`
	ExpectedTokenID   string `json:"expectedTokenID"`
}

func main() {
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

	//assetid: every topic is new assetid (created while issuing)
	asset21Tokens := map[string]Asset21Config{
		"T2056": {
			ApproverPubKeyHex: "034ddd5b89fd8b87ff1152a353dbe7ae79ab0320de63c1228d9558af00e115107e",
			ExpectedProtocol:  "asset-21",
			ExpectedOperation: "transfer",
			ExpectedSymbol:    "T2056",
			ExpectedTokenID:   "8668cb38ec83847b7d04694aac32b126dfdc450416a3e3c8e5c7f271e2092a9c_0",
		},
	}

	asset21LookupService := engine.NewAsset21LookupService(mongoStorage)

	engineCfg := engine.Engine{
		Storage:      mongoStorage,
		ChainTracker: nil,
		Managers:     make(map[string]engine.TopicManager),
		LookupServices: map[string]engine.LookupService{
			"asset21": asset21LookupService,
		},
	}

	for symbol, config := range asset21Tokens {

		atm := engine.NewAsset21TopicManager(
			config.ApproverPubKeyHex,
			config.ExpectedProtocol,
			config.ExpectedOperation,
			config.ExpectedSymbol,
			config.ExpectedTokenID,
		)
		engineCfg.Managers[symbol] = atm
		log.Printf("Registered Asset21 Topic Manager for symbol: %s\n", symbol)
	}

	eng := engine.NewEngine(engineCfg)
	log.Println("Engine initialized.")

	log.Println("\n--- Registered Topic Managers ---")
	managers := eng.ListTopicManagers()
	if len(managers) == 0 {
		log.Println("No topic managers registered.")
	}
	for name, meta := range managers {
		log.Printf("Topic: %s, Name: %s, Description: %s, Version: %s\n", name, meta.Name, meta.Description, meta.Version)
	}

	log.Println("\n--- Registered Lookup Services ---")
	lookupServices := eng.ListLookupServiceProviders()
	if len(lookupServices) == 0 {
		log.Println("No lookup services registered.")
	}
	for name, meta := range lookupServices {
		log.Printf("Service: %s, Name: %s, Description: %s, Version: %s\n", name, meta.Name, meta.Description, meta.Version)
	}

	// Load server configuration
	cfg, err := config.LoadFromPath("app-config.yaml", "OVERLAY")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Start the HTTP server
	s := server.New(
		server.WithEngine(eng),
		server.WithConfig(cfg),
	)
	log.Printf("Starting server on %s\n", s.SocketAddr())
	if err := s.ListenAndServe(ctx); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
