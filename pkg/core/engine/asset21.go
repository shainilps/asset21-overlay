package engine

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/bsv-blockchain/go-overlay-services/pkg/core/gasp"
	"github.com/bsv-blockchain/go-sdk/script"
	"github.com/bsv-blockchain/go-sdk/transaction"
)

const (
	// ASSET21_SCRIPT_PREFIX is the expected prefix for Asset21 inscription scripts: OP_FALSE OP_IF <ASSET_IDENTIFIER_HEX>
	ASSET21_SCRIPT_PREFIX = "OP_FALSE OP_IF 6173736574" // 6173736574 is hex for "asset"
	// ASSET21_SCRIPT_INFIX is the expected infix for Asset21 inscription scripts: OP_ENDIF
	ASSET21_SCRIPT_INFIX = "OP_ENDIF"
)

// ParseAsset21Output attempts to parse a transaction output's locking script
// to determine if it contains an Asset21 inscription.
// If it does, it extracts the inscription and the remaining locking script,
// and returns an Asset21UTXO.
// If it's not an Asset21 output, it returns nil, nil.
func ParseAsset21Output(tx *transaction.Transaction, outputIndex uint32) (*gasp.Asset21UTXO, error) {
	if tx == nil || outputIndex >= uint32(len(tx.Outputs)) {
		return nil, nil // Invalid input
	}

	output := tx.Outputs[outputIndex]
	if output == nil || output.LockingScript == nil {
		return nil, nil // Not an Asset21 output or invalid input
	}

	scriptASM := output.LockingScript.ToASM()
	scriptTokens := strings.Fields(scriptASM)

	// A minimal Asset21 script would look like:
	// OP_FALSE OP_IF 6173736574 <inscription_data_hex> OP_ENDIF <locking_script_parts...>
	// So, at least 5 tokens for the inscription wrapper + some for the actual locking script
	if len(scriptTokens) < 5 {
		return nil, nil
	}

	// Check for the prefix: OP_FALSE OP_IF 6173736574
	if scriptTokens[0] != "OP_FALSE" || scriptTokens[1] != "OP_IF" || scriptTokens[2] != "6173736574" {
		return nil, nil // Does not match Asset21 inscription pattern
	}

	// Find OP_ENDIF
	endIfIndex := -1
	for i := 3; i < len(scriptTokens); i++ {
		if scriptTokens[i] == ASSET21_SCRIPT_INFIX {
			endIfIndex = i
			break
		}
	}

	if endIfIndex == -1 || endIfIndex == 3 { // OP_ENDIF not found or inscription data is missing
		return nil, nil
	}

	inscriptionHex := scriptTokens[3]
	decodedInscription, err := hex.DecodeString(inscriptionHex)
	if err != nil {
		return nil, fmt.Errorf("engine: failed to decode Asset21 inscription hex: %w", err)
	}

	var inscription gasp.Asset21Inscription
	if err := json.Unmarshal(decodedInscription, &inscription); err != nil {
		return nil, fmt.Errorf("engine: failed to unmarshal Asset21 inscription JSON: %w", err)
	}

	// The remaining script after OP_ENDIF is the actual locking script
	var lockingScript []byte
	if endIfIndex+1 < len(scriptTokens) {
		remainingScriptASM := strings.Join(scriptTokens[endIfIndex+1:], " ")
		remainingScript, err := script.NewFromASM(remainingScriptASM)
		if err != nil {
			return nil, fmt.Errorf("engine: failed to parse Asset21 locking script from ASM: %w", err)
		}
		lockingScript = *remainingScript
	} else {
		// This case means there's no locking script after the inscription, which is an invalid Asset21 output
		return nil, errors.New("engine: Asset21 output missing locking script after inscription")
	}

	asset21UTXO := &gasp.Asset21UTXO{
		Output: gasp.Output{
			Txid:        *tx.TxID(), // Get the TxID from the transaction
			OutputIndex: outputIndex,
			Score:       0, // Score might need to be determined later or from context
		},
		Inscription:   inscription,
		LockingScript: lockingScript,
	}

	return asset21UTXO, nil
}

// ValidateAsset21UTXO performs basic validation on an Asset21UTXO.
// It checks the inscription fields and the structure of the locking script.
// Parameters like expectedProtocol, expectedOperation, etc., would typically come from
// a system configuration for the specific Asset21 token.
func ValidateAsset21UTXO(utxo *gasp.Asset21UTXO, expectedSymbol, expectedTokenID, approverPubKeyHex string) error {
	if utxo == nil {
		return errors.New("asset21 UTXO cannot be nil")
	}

	// 1. Inscription Validation
	if utxo.Inscription.Protocol != "asset-21" {
		return fmt.Errorf("inscription protocol mismatch: expected asset-21, got %s", utxo.Inscription.Protocol)
	}
	validOps := []string{"transfer", "deploy", "mint", "redeem"}
	opValid := false
	for _, op := range validOps {
		if utxo.Inscription.Operation == op {
			opValid = true
			break
		}
	}
	if !opValid {
		return fmt.Errorf("inscription operation invalid: got %s", utxo.Inscription.Operation)
	}
	amount, err := strconv.ParseUint(utxo.Inscription.Amount, 10, 64)
	if err != nil || amount == 0 {
		return errors.New("inscription amount must be a positive integer")
	}
	if utxo.Inscription.Symbol != expectedSymbol {
		return fmt.Errorf("inscription symbol mismatch: expected %s, got %s", expectedSymbol, utxo.Inscription.Symbol)
	}
	if utxo.Inscription.TokenID != expectedTokenID {
		return fmt.Errorf("inscription token ID mismatch: expected %s, got %s", expectedTokenID, utxo.Inscription.TokenID)
	}
	// Basic supply validation: for mint/redeem, currentSupply should be present
	if (utxo.Inscription.Operation == "mint" || utxo.Inscription.Operation == "redeem") && utxo.Inscription.CurrentSupply == "" {
		return errors.New("currentSupply required for mint/redeem operations")
	}
	// TODO: Full supply validation requires querying previous UTXOs from storage to verify currentSupply = previous + amount for mint, - for redeem
	// This would require modifying TopicManager interface to include storage access or validating at a higher level

	// 2. Locking Script Validation
	lockingScriptObj := script.Script(utxo.LockingScript)
	lockingScriptASM := (&lockingScriptObj).ToASM()
	lockingScriptTokens := strings.Fields(lockingScriptASM)

	// Expected pattern: OP_DUP OP_HASH160 <pubkeyhash> OP_EQUALVERIFY OP_CHECKSIGVERIFY <approver_pubkey_hex> OP_CHECKSIG
	// This makes it 7 tokens
	if len(lockingScriptTokens) != 7 {
		return fmt.Errorf("locking script has incorrect number of tokens: expected 7, got %d", len(lockingScriptTokens))
	}

	if !(lockingScriptTokens[0] == "OP_DUP" &&
		lockingScriptTokens[1] == "OP_HASH160" &&
		lockingScriptTokens[3] == "OP_EQUALVERIFY" &&
		lockingScriptTokens[4] == "OP_CHECKSIGVERIFY" &&
		lockingScriptTokens[6] == "OP_CHECKSIG") {
		return errors.New("invalid locking script structure")
	}

	// Validate the approver public key hex (token 5)
	if lockingScriptTokens[5] != approverPubKeyHex {
		return fmt.Errorf("approver public key mismatch in locking script: expected %s, got %s", approverPubKeyHex, lockingScriptTokens[5])
	}

	return nil
}
