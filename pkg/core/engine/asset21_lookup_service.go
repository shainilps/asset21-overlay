package engine

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/bsv-blockchain/go-sdk/chainhash"
	"github.com/bsv-blockchain/go-sdk/overlay"
	"github.com/bsv-blockchain/go-sdk/overlay/lookup"
	"github.com/bsv-blockchain/go-sdk/transaction"
)

// Asset21LookupService is a lookup service for Asset21 tokens.
type Asset21LookupService struct {
	storage Storage
}

// NewAsset21LookupService creates a new Asset21LookupService.
func NewAsset21LookupService(storage Storage) *Asset21LookupService {
	return &Asset21LookupService{
		storage: storage,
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

	outputs := make([]*lookup.OutputListItem, len(utxos))
	for i, utxo := range utxos {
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
	return "Looks up Asset21 token information."
}

// GetMetaData returns metadata for the Asset21 lookup service.
func (s *Asset21LookupService) GetMetaData() *overlay.MetaData {
	return &overlay.MetaData{
		Name:        "asset21-lookup",
		Description: "Asset21 Lookup Service",
		Version:     "1.0.0",
	}
}