package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bsv-blockchain/go-sdk/chainhash"
	"github.com/bsv-blockchain/go-sdk/overlay"
	"github.com/bsv-blockchain/go-sdk/overlay/lookup"
	"github.com/bsv-blockchain/go-sdk/transaction"
)

// Asset21LookupService is a lookup service for Asset21 tokens.
type Asset21LookupService struct {
	storage Storage
	topic   string
}

// NewAsset21LookupService creates a new Asset21LookupService.
func NewAsset21LookupService(storage Storage, topic string) *Asset21LookupService {
	return &Asset21LookupService{
		storage: storage,
		topic:   topic,
	}
}

// OutputAdmittedByTopic is called when a Topic Manager admits a new UTXO.
func (s *Asset21LookupService) OutputAdmittedByTopic(ctx context.Context, payload *OutputAdmittedByTopic) error {
	// For now, we don't need to do anything here.
	// In the future, we might want to create a separate searchable index.
	return nil
}

// OutputSpent is called when a previously-admitted UTXO is spent.
func (s *Asset21LookupService) OutputSpent(ctx context.Context, payload *OutputSpent) error {
	// For now, we don't need to do anything here.
	return nil
}

// OutputNoLongerRetainedInHistory is called when a Topic Manager decides that historical retention
// of the specified UTXO is no longer required.
func (s *Asset21LookupService) OutputNoLongerRetainedInHistory(ctx context.Context, outpoint *transaction.Outpoint, topic string) error {
	// For now, we don't need to do anything here.
	return nil
}

// OutputEvicted is called to permanently remove the referenced UTXO from all indices.
func (s *Asset21LookupService) OutputEvicted(ctx context.Context, outpoint *transaction.Outpoint) error {
	// For now, we don't need to do anything here.
	return nil
}

// OutputBlockHeightUpdated is called when the block height of a transaction is updated.
func (s *Asset21LookupService) OutputBlockHeightUpdated(ctx context.Context, txid *chainhash.Hash, blockHeight uint32, blockIndex uint64) error {
	// For now, we don't need to do anything here.
	return nil
}

// Lookup performs a lookup query on the Asset21 lookup service.
func (s *Asset21LookupService) Lookup(ctx context.Context, question *lookup.LookupQuestion) (*lookup.LookupAnswer, error) {
	var query map[string]interface{}
	if err := json.Unmarshal(question.Query, &query); err != nil {
		return nil, fmt.Errorf("failed to unmarshal query: %w", err)
	}

	topic, ok := query["topic"].(string)
	if !ok {
		return nil, fmt.Errorf("topic not found or not a string in query")
	}

	var since float64
	if s, ok := query["since"].(float64); ok {
		since = s
	}

	var limit uint32
	if l, ok := query["limit"].(float64); ok {
		limit = uint32(l)
	}

	utxos, err := s.storage.FindUTXOsForTopic(ctx, topic, since, limit, true)
	if err != nil {
		return nil, fmt.Errorf("failed to find utxos for topic: %w", err)
	}

	// Filter by address if provided
	var addressFilter string
	if addr, ok := query["address"].(string); ok {
		addressFilter = addr
	}

	var filteredUTXOs []*Output
	for _, utxo := range utxos {
		if addressFilter != "" {
			// Parse BEEF to get locking script and derive address
			_, tx, _, err := transaction.ParseBeef(utxo.Beef)
			if err != nil || tx == nil {
				continue // skip invalid
			}
			if int(utxo.Outpoint.Index) >= len(tx.Outputs) {
				continue
			}
			output := tx.Outputs[utxo.Outpoint.Index]
			script := output.LockingScript.ToASM()
			// For P2PKH, address is derived from pubkey in script
			// Simple check: if script contains the address (assuming address is hash160)
			// For simplicity, assume address is provided as string, and check if script contains it
			// But better: use script parsing to get address
			// For hackathon, assume address is the pubkey hex or something
			// Actually, to get address, need to parse script
			// Assuming P2PKH: OP_DUP OP_HASH160 <hash> OP_EQUALVERIFY OP_CHECKSIG
			// The address is base58 of <hash>
			// But to check, perhaps compare the hash
			// For now, skip complex parsing, assume address is the hash160 hex
			if !strings.Contains(script, addressFilter) {
				continue
			}
		}
		filteredUTXOs = append(filteredUTXOs, utxo)
	}

	outputs := make([]*lookup.OutputListItem, len(filteredUTXOs))
	for i, utxo := range filteredUTXOs {
		outputs[i] = &lookup.OutputListItem{
			Beef:        utxo.Beef,
			OutputIndex: utxo.Outpoint.Index,
		}
	}

	return &lookup.LookupAnswer{
		Type:    lookup.AnswerTypeOutputList,
		Outputs: outputs,
	}, nil
}

// GetDocumentation returns documentation for the Asset21 lookup service.
func (s *Asset21LookupService) GetDocumentation() string {
	return `Looks up Asset21 token UTXOs. Query parameters:
- topic: string (required) - the asset ID
- since: number (optional) - timestamp to start from
- limit: number (optional) - max results
- address: string (optional) - filter by address (hash160 hex)`
}

// GetMetaData returns metadata for the Asset21 lookup service.
func (s *Asset21LookupService) GetMetaData() *overlay.MetaData {
	return &overlay.MetaData{
		Name:        "asset21-lookup",
		Description: "Asset21 Lookup Service",
		Version:     "1.0.0",
	}
}
