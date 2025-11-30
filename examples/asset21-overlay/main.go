package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/bsv-blockchain/go-sdk/overlay"
	"github.com/bsv-blockchain/go-sdk/transaction/chaintracker"
	"github.com/bsv-blockchain/go-overlay-services/pkg/core/engine"
	"github.com/bsv-blockchain/go-sdk/chainhash"
	"github.com/bsv-blockchain/go-sdk/transaction"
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

	// --- 1. Define Asset21 Token Configurations ---
	// In a real application, this would come from a config file, database, etc.
	// We use the example provided by the user.
	asset21Tokens := map[string]Asset21Config{
		"T2056": {
			ApproverPubKeyHex: "034ddd5b89fd8b87ff1152a353dbe7ae79ab0320de63c1228d9558af00e115107e",
			ExpectedProtocol:  "asset-21",
			ExpectedOperation: "transfer",
			ExpectedSymbol:    "T2056",
			ExpectedTokenID:   "8668cb38ec83847b7d04694aac32b126dfdc450416a3e3c8e5c7f271e2092a9c_0",
		},
		// Add more asset21 symbols here as needed
		// "MYTOKEN": {
		// 	ApproverPubKeyHex: "...",
		// 	ExpectedProtocol:  "asset-21",
		// 	ExpectedOperation: "mint",
		// 	ExpectedSymbol:    "MYTOKEN",
		// 	ExpectedTokenID:   "...",
		// },
	}

	// --- 2. Initialize the Engine Configuration ---
	engineCfg := engine.Engine{
		// Storage: must be provided by a concrete implementation (e.g., in-memory, database)
		// For this example, we'll use a dummy in-memory storage.
		Storage:      &mockStorage{}, // Placeholder for a real storage implementation
		ChainTracker: &mockChainTracker{}, // Placeholder for a real chain tracker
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
		log.Printf("Topic: %s, Name: %s, Description: %s, Version: %s\n", name, meta.Description, meta.Version)
	}

	// --- Dummy Transaction Submission Example (conceptual) ---
	// This part is conceptual as we don't have a live transaction or BEEF.
	// You would typically:
	// 1. Get a transaction's BEEF data.
	// 2. Identify the relevant topic (symbol) from the transaction's outputs (e.g., by parsing its inscription).
	// 3. Construct an overlay.TaggedBEEF with the correct topic(s).
	// 4. Call eng.Submit().

	// Example: Try to submit a dummy transaction for "T2056"
	dummyTxBeef := []byte("dummy_beef_data_for_T2056") // Replace with actual BEEF
	// In a real scenario, you would parse the transaction inside dummyTxBeef to find its symbol.
	// For this example, we assume we want to submit for "T2056"
	targetTopic := "T2056"

	if _, ok := eng.Managers[targetTopic]; ok {
		log.Printf("\nAttempting to submit dummy transaction for topic: %s\n", targetTopic)
		_, err := eng.Submit(context.Background(), overlay.TaggedBEEF{
			Topics: []string{targetTopic},
			Beef:   dummyTxBeef,
		}, engine.SubmitModeCurrent, nil)

		if err != nil {
			log.Printf("Dummy submission for %s failed (expected due to dummy data): %v\n", targetTopic, err)
		} else {
			log.Printf("Dummy submission for %s succeeded (unexpected with dummy data)\n", targetTopic)
		}
	} else {
		log.Printf("Topic %s not found for submission.\n", targetTopic)
	}

	log.Println("\nAsset21 Overlay Service Example Finished.")
}

// --- Mock Implementations for demonstration purposes ---

// mockStorage implements the engine.Storage interface with basic in-memory functionality.
// This is NOT a production-ready storage.
type mockStorage struct{}

func (m *mockStorage) InsertOutput(ctx context.Context, utxo *engine.Output) error {
	log.Printf("MockStorage: Inserted output for TxID %s, Index %d, Topic %s. Asset21: %v\n", utxo.Outpoint.Txid.String(), utxo.Outpoint.Index, utxo.Topic, utxo.Asset21Inscription != nil)
	return nil
}
func (m *mockStorage) FindOutput(ctx context.Context, outpoint *transaction.Outpoint, topic *string, spent *bool, includeBEEF bool) (*engine.Output, error) {
	return nil, engine.ErrNotFound // Always not found for this mock
}
func (m *mockStorage) FindOutputs(ctx context.Context, outpoints []*transaction.Outpoint, topic string, spent *bool, includeBEEF bool) ([]*engine.Output, error) {
	return nil, nil
}
func (m *mockStorage) FindOutputsForTransaction(ctx context.Context, txid *chainhash.Hash, includeBEEF bool) ([]*engine.Output, error) {
	return nil, nil
}
func (m *mockStorage) FindUTXOsForTopic(ctx context.Context, topic string, since float64, limit uint32, includeBEEF bool) ([]*engine.Output, error) {
	return nil, nil
}
func (m *mockStorage) DeleteOutput(ctx context.Context, outpoint *transaction.Outpoint, topic string) error { return nil }
func (m *mockStorage) MarkUTXOsAsSpent(ctx context.Context, outpoints []*transaction.Outpoint, topic string, spendTxid *chainhash.Hash) error {
	log.Printf("MockStorage: Marked %d UTXOs as spent for topic %s by TxID %s\n", len(outpoints), topic, spendTxid.String())
	return nil
}
func (m *mockStorage) UpdateConsumedBy(ctx context.Context, outpoint *transaction.Outpoint, topic string, consumedBy []*transaction.Outpoint) error {
	return nil
}
func (m *mockStorage) UpdateTransactionBEEF(ctx context.Context, txid *chainhash.Hash, beef []byte) error { return nil }
func (m *mockStorage) UpdateOutputBlockHeight(ctx context.Context, outpoint *transaction.Outpoint, topic string, blockHeight uint32, blockIndex uint64, ancillaryBeef []byte) error {
	return nil
}
func (m *mockStorage) InsertAppliedTransaction(ctx context.Context, tx *overlay.AppliedTransaction) error { return nil }
func (m *mockStorage) DoesAppliedTransactionExist(ctx context.Context, tx *overlay.AppliedTransaction) (bool, error) {
	return false, nil
}
func (m *mockStorage) UpdateLastInteraction(ctx context.Context, host, topic string, since float64) error { return nil }
func (m *mockStorage) GetLastInteraction(ctx context.Context, host, topic string) (float64, error) { return 0, nil }

// mockChainTracker implements the chaintracker.ChainTracker interface.
type mockChainTracker struct{}

func (m *mockChainTracker) GetMerkleProof(ctx context.Context, txID *chainhash.Hash) (*transaction.MerklePath, error) {
	return nil, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) GetRawTransaction(ctx context.Context, txID *chainhash.Hash) (*transaction.Transaction, error) {
	return nil, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) GetBlockHeader(ctx context.Context, blockHash *chainhash.Hash) ([]byte, error) {
	return nil, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) GetBlockHeight(ctx context.Context, blockHash *chainhash.Hash) (uint32, error) {
	return 0, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) OnNewTransactions(fn chaintracker.OnNewTransactionsCallback) {}
func (m *mockChainTracker) OnNewMempoolTransactions(fn chaintracker.OnNewTransactionsCallback) {}
func (m *mockChainTracker) OnNewBlockTransactions(fn chaintracker.OnNewTransactionsCallback) {}
func (m *mockChainTracker) SubscribeNewTransactions(ctx context.Context) (<-chan *chaintracker.NewTransaction, error) {
	ch := make(chan *chaintracker.NewTransaction)
	close(ch)
	return ch, nil
}
func (m *mockChainTracker) SubscribeNewMempoolTransactions(ctx context.Context) (<-chan *chaintracker.NewTransaction, error) {
	ch := make(chan *chaintracker.NewTransaction)
	close(ch)
	return ch, nil
}
func (m *mockChainTracker) SubscribeNewBlockTransactions(ctx context.Context) (<-chan *chaintracker.NewTransaction, error) {
	ch := make(chan *chaintracker.NewTransaction)
	close(ch)
	return ch, nil
}
func (m *mockChainTracker) SetNewTransactionCallback(fn chaintracker.OnNewTransactionsCallback) {}
func (m *mockChainTracker) SetNewBlockCallback(fn chaintracker.OnNewBlockCallback) {}
func (m *mockChainTracker) LatestBlock() *chainhash.Hash { return nil }
func (m *mockChainTracker) WaitForChainSync(ctx context.Context, checkInterval time.Duration) error { return nil }
func (m *mockChainTracker) GetUnconfirmedTransaction(ctx context.Context, txID *chainhash.Hash) (*transaction.Transaction, error) {
	return nil, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) GetTransaction(ctx context.Context, txID *chainhash.Hash) (*chaintracker.TransactionResult, error) {
	return nil, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) GetTransactionsByBlockHeight(ctx context.Context, blockHeight uint64) ([]*chainhash.Hash, error) {
	return nil, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) GetBlockByHeight(ctx context.Context, blockHeight uint64) (*chainhash.Hash, error) {
	return nil, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) GetBlockHash(ctx context.Context, height uint64) (*chainhash.Hash, error) {
	return nil, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) GetBlockHeaderRaw(ctx context.Context, blockHash *chainhash.Hash) ([]byte, error) {
	return nil, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) GetBlock(ctx context.Context, blockHash *chainhash.Hash) ([]byte, error) {
	return nil, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) GetBlockOverview(ctx context.Context, blockHash *chainhash.Hash) (*chaintracker.BlockOverview, error) {
	return nil, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) GetLatestBlock(ctx context.Context) (*chaintracker.BlockOverview, error) {
	return nil, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) GetBlockHeaderByHeight(ctx context.Context, height uint64) (*chaintracker.BlockHeader, error) {
	return nil, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) GetRawTransactionBytes(ctx context.Context, txID *chainhash.Hash) ([]byte, error) {
	return nil, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) CurrentBlockHeight(ctx context.Context) (uint32, error) {
	return 0, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) GetMerkleProofByTxID(ctx context.Context, txID *chainhash.Hash) (*transaction.MerklePath, error) {
	return nil, fmt.Errorf("mockChainTracker: not implemented")
}
func (m *mockChainTracker) GetTransactionAndMerkleProof(ctx context.Context, txID *chainhash.Hash) (*transaction.Transaction, *transaction.MerklePath, error) {
	return nil, nil, fmt.Errorf("mockChainTracker: not implemented")
}
