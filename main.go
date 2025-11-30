package main

import (
	"context"
	"log"
	"os"

	"github.com/bsv-blockchain/go-sdk/overlay"
	// No chaintracker, chainhash, or transaction imports needed anymore
	"github.com/bsv-blockchain/go-overlay-services/pkg/core/engine"
	"github.com/bsv-blockchain/go-overlay-services/pkg/storage/mongodb" // Import MongoStorage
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
	log.Println("Starting Asset21 Overlay Service Example...")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// --- MongoDB Setup ---
	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017" // Default to local Docker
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

	// --- 1. Define Asset21 Token Configurations ---
	asset21Tokens := map[string]Asset21Config{
		"T2056": {
			ApproverPubKeyHex: "034ddd5b89fd8b87ff1152a353dbe7ae79ab0320de63c1228d9558af00e115107e",
			ExpectedProtocol:  "asset-21",
			ExpectedOperation: "transfer",
			ExpectedSymbol:    "T2056",
			ExpectedTokenID:   "8668cb38ec83847b7d04694aac32b126dfdc450416a3e3c8e5c7f271e2092a9c_0",
		},
	}

	// --- 2. Initialize the Engine Configuration ---
	engineCfg := engine.Engine{
		Storage:      mongoStorage,                         // Use MongoStorage
		ChainTracker: nil,                                  // Intentionally set to nil; chain verification is skipped in this example
		Managers:     make(map[string]engine.TopicManager), // Initialize Managers map
	}

	// --- 3. Dynamically Register Asset21 Topic Managers for Each Symbol ---
	for symbol, config := range asset21Tokens {

		atm := engine.NewAsset21TopicManager(
			config.ApproverPubKeyHex,
			config.ExpectedProtocol,
			config.ExpectedOperation,
			config.ExpectedSymbol,
			config.ExpectedTokenID,
		)
		engineCfg.Managers[symbol] = atm // Register under the symbol name as the topic
		log.Printf("Registered Asset21 Topic Manager for symbol: %s\n", symbol)
	}

	// --- 4. Create the Engine Instance ---
	eng := engine.NewEngine(engineCfg)
	log.Println("Engine initialized.")

	// --- 5. Demonstrate Usage (e.g., List Topic Managers) ---
	log.Println("\n--- Registered Topic Managers ---")
	managers := eng.ListTopicManagers()
	if len(managers) == 0 {
		log.Println("No topic managers registered.")
	}
	for name, meta := range managers {
		log.Printf("Topic: %s, Name: %s, Description: %s, Version: %s\n", name, meta.Name, meta.Description, meta.Version)
	}

	// --- Dummy Transaction Submission Example (conceptual) ---
	dummyTxBeef := []byte("dummy_beef_data_for_T2056")
	targetTopic := "T2056"

	if _, ok := eng.Managers[targetTopic]; ok {
		log.Printf("\nAttempting to submit dummy transaction for topic: %s\n", targetTopic)
		_, err := eng.Submit(context.Background(), overlay.TaggedBEEF{
			Topics: []string{targetTopic},
			Beef:   dummyTxBeef,
		}, engine.SubmitModeCurrent, nil)

		if err != nil {
			log.Printf("Dummy submission for %s failed (expected due to dummy data, ChainTracker is nil): %v\n", targetTopic, err)
		} else {
			log.Printf("Dummy submission for %s succeeded (unexpected with dummy data)\n", targetTopic)
		}
	} else {
		log.Printf("Topic %s not found for submission.\n", targetTopic)
	}

	log.Println("\nAsset21 Overlay Service Example Finished.")
}
