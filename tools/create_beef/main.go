package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"

	"github.com/bsv-blockchain/go-sdk/script"
	"github.com/bsv-blockchain/go-sdk/transaction"
	"github.com/bsv-blockchain/go-overlay-services/pkg/core/gasp"
)

func main() {
	// 1. Create an Asset21Inscription
	inscription := gasp.Asset21Inscription{
		Protocol:  "asset-21",
		Operation: "transfer",
		Symbol:    "T2056",
		TokenID:   "8668cb38ec83847b7d04694aac32b126dfdc450416a3e3c8e5c7f271e2092a9c_0",
		Amount:    "100",
	}

	// 2. Marshal to JSON and hex-encode
	inscriptionJSON, err := json.Marshal(inscription)
	if err != nil {
		log.Fatalf("Failed to marshal inscription: %v", err)
	}
	inscriptionHex := hex.EncodeToString(inscriptionJSON)

	// 3. Construct the full locking script
	approverPubKeyHex := "034ddd5b89fd8b87ff1152a353dbe7ae79ab0320de63c1228d9558af00e115107e"
	// A dummy pubkeyhash for the P2PKH part
	pubKeyHash := "0000000000000000000000000000000000000000"

	scriptASM := fmt.Sprintf("OP_FALSE OP_IF 6173736574 %s OP_ENDIF OP_DUP OP_HASH160 %s OP_EQUALVERIFY OP_CHECKSIGVERIFY %s OP_CHECKSIG",
		inscriptionHex, pubKeyHash, approverPubKeyHex)

	lockingScript, err := script.NewFromASM(scriptASM)
	if err != nil {
		log.Fatalf("Failed to create locking script: %v", err)
	}

	// 4. Create a transaction with an output containing this locking script
	tx := transaction.NewTransaction()
	tx.AddOutput(&transaction.TransactionOutput{
		Satoshis:      1,
		LockingScript: lockingScript,
	})

	// 5. Create a BEEF from this transaction
	beef, err := transaction.NewBeefFromTransaction(tx)
	if err != nil {
		log.Fatalf("Failed to create BEEF: %v", err)
	}

	// 6. Print the BEEF as a hex string
	beefBytes, err := beef.AtomicBytes(tx.TxID())
	if err != nil {
		log.Fatalf("Failed to get BEEF bytes: %v", err)
	}

	fmt.Println(hex.EncodeToString(beefBytes))
}
