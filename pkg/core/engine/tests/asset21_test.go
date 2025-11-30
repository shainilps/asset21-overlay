package engine_test

import (
	"context"
	"testing"

	"github.com/bsv-blockchain/go-sdk/script"
	"github.com/bsv-blockchain/go-sdk/transaction"
	"github.com/stretchr/testify/assert"
	"github.com/bsv-blockchain/go-overlay-services/pkg/core/engine"
)

func TestAsset21ParsingAndValidation(t *testing.T) {
	// Example Asset21 script from user description
	// Corrected inscriptionHex with genesis 8668...
	inscriptionHex := "7b22616d74223a22363030222c22646563223a2230222c2267656e65736973223a22383636386362333865633833383437623764303436393461616333326231323664666463343530343136613365336338653563376632373165323039326139635f30222c226f70223a227472616e73666572222c2270223a2261737365742d3231222c2273796d223a225432303536227d"
	approverPubKeyHex := "034ddd5b89fd8b87ff1152a353dbe7ae79ab0320de63c1228d9558af00e115107e"
	lockingScriptASM := "OP_DUP OP_HASH160 e76aaaa5b6f74c7b990441089c8f592ecdf5e443 OP_EQUALVERIFY OP_CHECKSIGVERIFY " + approverPubKeyHex + " OP_CHECKSIG"
	fullScriptASM := "OP_FALSE OP_IF 6173736574 " + inscriptionHex + " OP_ENDIF " + lockingScriptASM

	fullScript, err := script.NewFromASM(fullScriptASM)
	assert.NoError(t, err)

	// Create a dummy transaction and output
	tx := transaction.NewTransaction()
	tx.AddOutput(&transaction.TransactionOutput{
		Satoshis:      1,
		LockingScript: fullScript,
	})
	txid := tx.TxID()
	outputIndex := uint32(0)

	t.Run("ParseAsset21Output success", func(t *testing.T) {
		asset21UTXO, err := engine.ParseAsset21Output(tx, outputIndex)
		assert.NoError(t, err)
		assert.NotNil(t, asset21UTXO)

		assert.Equal(t, *txid, asset21UTXO.Output.Txid)
		assert.Equal(t, outputIndex, asset21UTXO.Output.OutputIndex)
		assert.Equal(t, "600", asset21UTXO.Inscription.Amount)
		assert.Equal(t, "0", asset21UTXO.Inscription.Decimal)
		// Now, Asset21Inscription.TokenID maps to "genesis"
		assert.Equal(t, "8668cb38ec83847b7d04694aac32b126dfdc450416a3e3c8e5c7f271e2092a9c_0", asset21UTXO.Inscription.TokenID)
		assert.Equal(t, "transfer", asset21UTXO.Inscription.Operation)
		assert.Equal(t, "asset-21", asset21UTXO.Inscription.Protocol)
		assert.Equal(t, "T2056", asset21UTXO.Inscription.Symbol)
		
		lockingScriptObj, err := script.NewFromASM(lockingScriptASM)
		assert.NoError(t, err)
		parsedLockingScriptObj := script.Script(asset21UTXO.LockingScript)
		assert.Equal(t, lockingScriptObj.ToASM(), (&parsedLockingScriptObj).ToASM())
	})

	t.Run("ValidateAsset21UTXO success", func(t *testing.T) {
		asset21UTXO, err := engine.ParseAsset21Output(tx, outputIndex)
		assert.NoError(t, err)
		assert.NotNil(t, asset21UTXO)

		// Compare against asset21UTXO.Inscription.TokenID (which is now genesis)
		err = engine.ValidateAsset21UTXO(asset21UTXO,
			"asset-21",
			"transfer",
			"T2056",
			"8668cb38ec83847b7d04694aac32b126dfdc450416a3e3c8e5c7f271e2092a9c_0",
			approverPubKeyHex,
		)
		assert.NoError(t, err)
	})

	t.Run("IdentifyAdmissibleOutputs success for asset21TopicManager", func(t *testing.T) {
		atm := engine.NewAsset21TopicManager(
			approverPubKeyHex,
			"asset-21",
			"transfer",
			"T2056",
			"8668cb38ec83847b7d04694aac32b126dfdc450416a3e3c8e5c7f271e2092a9c_0",
		)

		beefObj, err := transaction.NewBeefFromTransaction(tx)
		assert.NoError(t, err)
		beefBytes, err := beefObj.AtomicBytes(txid)
		assert.NoError(t, err)

		admittance, err := atm.IdentifyAdmissibleOutputs(context.Background(), beefBytes, nil)
		assert.NoError(t, err)
		assert.Len(t, admittance.OutputsToAdmit, 1)
		assert.Equal(t, uint32(0), admittance.OutputsToAdmit[0])
		assert.Len(t, admittance.CoinsToRetain, 0) // No previous coins in this test
	})
}

func TestNewEngineAsset21ManagerRegistration(t *testing.T) {
	e := engine.NewEngine(engine.Engine{}) // Initialize engine with default config

	assert.NotNil(t, e)
	assert.Empty(t, e.Managers) // Managers map should be empty by default

	// This part of the test now correctly reflects that asset21 managers are
	// registered dynamically based on symbol, not hardcoded into NewEngine.
}