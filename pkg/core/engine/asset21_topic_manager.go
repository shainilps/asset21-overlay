package engine

import (
	"context"
	"errors"
	"log/slog"

	"github.com/bsv-blockchain/go-sdk/overlay"
	"github.com/bsv-blockchain/go-sdk/transaction"
)

// Asset21TopicManager implements the TopicManager interface for Asset21 tokens.
type Asset21TopicManager struct {
	// Configuration specific to Asset21, e.g., the approver public key, protocol details
	// This would likely be loaded from system config or passed during initialization.
	ApproverPubKeyHex string
	ExpectedProtocol  string
	ExpectedOperation string
	ExpectedSymbol    string
	ExpectedTokenID   string
}

// NewAsset21TopicManager creates a new instance of Asset21TopicManager.
func NewAsset21TopicManager(approverPubKeyHex, expectedProtocol, expectedOperation, expectedSymbol, expectedTokenID string) *Asset21TopicManager {
	return &Asset21TopicManager{
		ApproverPubKeyHex: approverPubKeyHex,
		ExpectedProtocol:  expectedProtocol,
		ExpectedOperation: expectedOperation,
		ExpectedSymbol:    expectedSymbol,
		ExpectedTokenID:   expectedTokenID,
	}
}

// IdentifyAdmissibleOutputs identifies and validates Asset21 outputs within a transaction.
func (atm *Asset21TopicManager) IdentifyAdmissibleOutputs(ctx context.Context, beef []byte, previousCoins map[uint32]*transaction.TransactionOutput) (overlay.AdmittanceInstructions, error) {
	// 1. Parse the BEEF to get the transaction
	_, tx, _, err := transaction.ParseBeef(beef)
	if err != nil {
		slog.Error("asset21: failed to parse BEEF in IdentifyAdmissibleOutputs", "error", err)
		return overlay.AdmittanceInstructions{}, err
	}
	if tx == nil {
		return overlay.AdmittanceInstructions{}, errors.New("asset21: transaction is nil after BEEF parse")
	}

	admittance := overlay.AdmittanceInstructions{
		OutputsToAdmit: make([]uint32, 0),
		CoinsToRetain:  make([]uint32, 0),
	}

	// Iterate through transaction outputs
	for i := uint32(0); i < uint32(len(tx.Outputs)); i++ {
		asset21UTXO, err := ParseAsset21Output(tx, i)
		if err != nil {
			slog.Warn("asset21: failed to parse potential Asset21 output", "output_index", i, "error", err)
			continue // Not an Asset21 output, or malformed, skip
		}
		if asset21UTXO == nil {
			continue // Not an Asset21 output
		}

		// Validate the parsed Asset21UTXO
		err = ValidateAsset21UTXO(asset21UTXO,
			atm.ExpectedProtocol,
			atm.ExpectedOperation,
			atm.ExpectedSymbol,
			atm.ExpectedTokenID,
			atm.ApproverPubKeyHex,
		)
		if err != nil {
			slog.Warn("asset21: Asset21 output validation failed", "output_index", i, "error", err)
			continue // Malformed Asset21 output, skip
		}

		// If parsing and validation succeed, this is an admissible Asset21 output
		admittance.OutputsToAdmit = append(admittance.OutputsToAdmit, i)
	}

	// For inputs (previousCoins), we would typically check if they are also valid Asset21 coins
	// and if they are being correctly spent according to Asset21 rules.
	// For this initial implementation, we'll assume any input coins that are Asset21 are "retained"
	// for the purpose of demonstrating the flow, but full validation of inputs
	// (e.g., matching genesis, amount checks, etc.) would be more complex.
	// The previousCoins map contains original transaction outputs for the inputs being spent.
	// We need to parse these `previousCoins` as Asset21UTXOs and validate them.
	for idx := range previousCoins {
		// As a placeholder, we'll just retain all previous coins assuming they were valid Asset21 coins
		// in the previous state. A more robust solution would involve fetching the original transaction
		// containing `prevOutput` to properly parse it as an Asset21UTXO and validate it.
		// For now, simply adding to CoinsToRetain.
		admittance.CoinsToRetain = append(admittance.CoinsToRetain, idx)
	}

	return admittance, nil
}

// IdentifyNeededInputs identifies any inputs that are needed by this Asset21 transaction.
// This is a placeholder for more complex Asset21 transaction rules.
func (atm *Asset21TopicManager) IdentifyNeededInputs(ctx context.Context, beef []byte) ([]*transaction.Outpoint, error) {
	// For a basic Asset21 transfer, usually, no *additional* inputs are explicitly "needed" beyond those in the transaction.
	// This function is more relevant for complex overlay protocols that might require proofs or other external data.
	// For now, return empty.
	return []*transaction.Outpoint{}, nil
}

// GetDocumentation provides documentation for the Asset21 topic manager.
func (atm *Asset21TopicManager) GetDocumentation() string {
	return "This topic manager handles the admission and validation of Asset21 tokens, a new token protocol. It identifies UTXOs conforming to the Asset21 inscription and locking script pattern."
}

// GetMetaData provides metadata for the Asset21 topic manager.
func (atm *Asset21TopicManager) GetMetaData() *overlay.MetaData {
	return &overlay.MetaData{
		Name:        "Asset21 Token Protocol",
		Description: "Manages Asset21 tokens, enabling their recognition as UTXOs within the overlay services.",
		Icon:        "https://example.com/asset21-icon.png", // Placeholder
		Version:     "1.0.0",
	}
}

