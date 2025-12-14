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
	ExpectedGenesis   string
}

// NewAsset21TopicManager creates a new instance of Asset21TopicManager.
func NewAsset21TopicManager(approverPubKeyHex, expectedProtocol, expectedOperation, expectedSymbol, expectedGenesis string) *Asset21TopicManager {
	return &Asset21TopicManager{
		ApproverPubKeyHex: approverPubKeyHex,
		ExpectedProtocol:  expectedProtocol,
		ExpectedOperation: expectedOperation,
		ExpectedSymbol:    expectedSymbol,
		ExpectedGenesis:   expectedGenesis,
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
			atm.ExpectedSymbol,
			atm.ExpectedGenesis,
			atm.ApproverPubKeyHex,
		)
		if err != nil {
			slog.Warn("asset21: Asset21 output validation failed", "output_index", i, "error", err)
			continue // Malformed Asset21 output, skip
		}

		// If parsing and validation succeed, this is an admissible Asset21 output
		admittance.OutputsToAdmit = append(admittance.OutputsToAdmit, i)
	}

	// For inputs (previousCoins), validate they are valid Asset21 coins for redeems/transfers
	// For mints, inputs may not be asset coins (e.g., funding inputs)
	for idx, prevOutput := range previousCoins {
		if prevOutput == nil {
			continue
		}
		// Parse the previous output as potential Asset21
		// Note: previousCoins are transaction.TransactionOutput, not full tx, so can't parse inscription directly
		// For full validation, would need to fetch the full previous tx from storage
		// TODO: Implement supply validation by querying storage for previous UTXOs and validating currentSupply
		// For redeems, ensure amount <= available in inputs
		// For now, retain all inputs as valid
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
