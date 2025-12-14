package asset21

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/bsv-blockchain/go-sdk/transaction"

	"github.com/bsv-blockchain/go-overlay-services/pkg/core/engine"
	"github.com/bsv-blockchain/go-sdk/overlay"
)

// Service handles asset21 operations
type Service struct {
	storage           *Asset21Storage
	engine            *engine.Engine
	approverPubKeyHex string
}

// NewService creates a new asset21 service
func NewService(eng *engine.Engine, storage *Asset21Storage, approverPubKeyHex string) *Service {
	return &Service{
		storage:           storage,
		engine:            eng,
		approverPubKeyHex: approverPubKeyHex,
	}
}

// IssueToken issues a new asset21 token by validating provided BEEF
func (s *Service) IssueToken(ctx context.Context, beefHex string, assetId string, symbol string, issuerAddress string) (*string, error) {
	// Parse BEEF
	beefBytes := []byte(beefHex)
	beef, tx, _, err := transaction.ParseBeef(beefBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse BEEF: %w", err)
	}
	if tx == nil {
		return nil, errors.New("invalid BEEF: no transaction")
	}

	// Validate output 0 has deploy inscription
	if len(tx.Outputs) == 0 {
		return nil, errors.New("transaction has no outputs")
	}
	output := tx.Outputs[0]
	scriptASM := output.LockingScript.ToASM()
	tokens := strings.Fields(scriptASM)
	if len(tokens) < 4 || tokens[0] != "OP_FALSE" || tokens[1] != "OP_RETURN" {
		return nil, errors.New("output 0 is not an inscription")
	}
	inscriptionHex := tokens[3]
	inscriptionBytes, err := hex.DecodeString(inscriptionHex)
	if err != nil {
		return nil, fmt.Errorf("failed to decode inscription: %w", err)
	}
	var inscription map[string]interface{}
	if err := json.Unmarshal(inscriptionBytes, &inscription); err != nil {
		return nil, fmt.Errorf("failed to unmarshal inscription: %w", err)
	}
	if op, ok := inscription["op"].(string); !ok || op != "deploy" {
		return nil, errors.New("inscription is not a deploy operation")
	}
	if p, ok := inscription["p"].(string); !ok || p != "asset-21" {
		return nil, errors.New("inscription protocol is not asset-21")
	}

	// Submit the transaction
	beefData, err := beef.Bytes()
	if err != nil {
		return nil, fmt.Errorf("failed to get beef bytes: %w", err)
	}
	taggedBEEF := overlay.TaggedBEEF{
		Beef:   beefData,
		Topics: []string{assetId},
	}
	_, err = s.engine.Submit(ctx, taggedBEEF, engine.SubmitModeCurrent, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to submit: %w", err)
	}

	txid := tx.TxID().String()

	record := &engine.TokenRecord{
		AssetID:        assetId,
		Symbol:         symbol,
		RedeemAddress:  issuerAddress,
		GenesisTxID:    txid,
		CreatedAt:      time.Now().Unix(),
		MinterHex:      hex.EncodeToString(beefData),
		CurrentSupply:  0,
		ApproverPubKey: hex.EncodeToString(s.engine.OverlayPrivateKey.PubKey().Compressed()),
	}
	err = s.storage.InsertTokenRecord(ctx, record)
	if err != nil {
		return nil, err
	}

	atm := engine.NewAsset21TopicManager(
		s.approverPubKeyHex,
		"asset-21",
		"transfer",
		record.Symbol,
		assetId,
	)
	ls := engine.NewAsset21LookupService(s.engine.Storage, assetId)

	s.engine.Mu.Lock()
	s.engine.Managers[assetId] = atm
	s.engine.LookupServices[assetId] = ls
	s.engine.Mu.Unlock()

	return &assetId, nil
}

// MintToken validates and submits a mint transaction provided by the user
func (s *Service) MintToken(ctx context.Context, beefHex string) (*string, error) {
	// Parse BEEF
	beefBytes := []byte(beefHex)
	_, tx, _, err := transaction.ParseBeef(beefBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse BEEF: %w", err)
	}
	if tx == nil {
		return nil, errors.New("invalid BEEF: no transaction")
	}

	// Validate output 0 has mint inscription
	if len(tx.Outputs) == 0 {
		return nil, errors.New("transaction has no outputs")
	}
	output := tx.Outputs[0]
	scriptASM := output.LockingScript.ToASM()
	tokens := strings.Fields(scriptASM)
	if len(tokens) < 4 || tokens[0] != "OP_FALSE" || tokens[1] != "OP_RETURN" {
		return nil, errors.New("output 0 is not an inscription")
	}
	inscriptionHex := tokens[3]
	inscriptionBytes, err := hex.DecodeString(inscriptionHex)
	if err != nil {
		return nil, fmt.Errorf("failed to decode inscription: %w", err)
	}
	var inscription map[string]interface{}
	if err := json.Unmarshal(inscriptionBytes, &inscription); err != nil {
		return nil, fmt.Errorf("failed to unmarshal inscription: %w", err)
	}
	if op, ok := inscription["op"].(string); !ok || op != "mint" {
		return nil, errors.New("inscription is not a mint operation")
	}
	if p, ok := inscription["p"].(string); !ok || p != "asset-21" {
		return nil, errors.New("inscription protocol is not asset-21")
	}
	assetID, ok := inscription["genesis"].(string)
	if !ok {
		return nil, errors.New("missing asset ID in inscription")
	}

	// Get token record and validate
	record, err := s.storage.GetTokenRecord(ctx, assetID)
	if err != nil {
		return nil, fmt.Errorf("failed to get token record: %w", err)
	}

	// Validate amount and update supply (assume amount is in inscription)
	amountStr, ok := inscription["amt"].(string)
	if !ok {
		return nil, errors.New("missing amount in inscription")
	}
	amount, err := strconv.ParseUint(amountStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid amount: %w", err)
	}
	newSupply := record.CurrentSupply + amount

	// Validate output 1 has deploy-chain with correct supply
	if len(tx.Outputs) < 2 {
		return nil, errors.New("mint transaction must have at least 2 outputs")
	}
	output1 := tx.Outputs[1]
	scriptASM1 := output1.LockingScript.ToASM()
	tokens1 := strings.Fields(scriptASM1)
	if len(tokens1) < 4 || tokens1[0] != "OP_FALSE" || tokens1[1] != "OP_RETURN" {
		return nil, errors.New("output 1 is not an inscription")
	}
	inscriptionHex1 := tokens1[3]
	inscriptionBytes1, err := hex.DecodeString(inscriptionHex1)
	if err != nil {
		return nil, fmt.Errorf("failed to decode inscription 1: %w", err)
	}
	var inscription1 map[string]interface{}
	if err := json.Unmarshal(inscriptionBytes1, &inscription1); err != nil {
		return nil, fmt.Errorf("failed to unmarshal inscription 1: %w", err)
	}
	if op1, ok := inscription1["op"].(string); !ok || op1 != "mint" {
		return nil, errors.New("output 1 is not a mint deploy-chain")
	}
	if supplyStr, ok := inscription1["currentSupply"].(string); !ok {
		return nil, errors.New("missing currentSupply in output 1")
	} else {
		expectedSupply := strconv.FormatUint(newSupply, 10)
		if supplyStr != expectedSupply {
			return nil, fmt.Errorf("invalid currentSupply in output 1: expected %s, got %s", expectedSupply, supplyStr)
		}
	}

	// Submit the transaction
	taggedBEEF := overlay.TaggedBEEF{
		Beef:   beefBytes,
		Topics: []string{assetID},
	}
	_, err = s.engine.Submit(ctx, taggedBEEF, engine.SubmitModeCurrent, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to submit: %w", err)
	}

	txid := tx.TxID().String()

	// Update record
	record.MinterHex = hex.EncodeToString(beefBytes)
	record.CurrentSupply = newSupply
	err = s.storage.UpdateTokenRecord(ctx, record)
	if err != nil {
		return nil, fmt.Errorf("failed to update token record: %w", err)
	}

	return &txid, nil
}

// BurnToken validates and submits a burn transaction provided by the user
func (s *Service) BurnToken(ctx context.Context, beefHex string) (*string, error) {
	// Parse BEEF
	beefBytes := []byte(beefHex)
	_, tx, _, err := transaction.ParseBeef(beefBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse BEEF: %w", err)
	}
	if tx == nil {
		return nil, errors.New("invalid BEEF: no transaction")
	}

	// Validate output 0 has burn inscription
	if len(tx.Outputs) == 0 {
		return nil, errors.New("transaction has no outputs")
	}
	output := tx.Outputs[0]
	scriptASM := output.LockingScript.ToASM()
	tokens := strings.Fields(scriptASM)
	if len(tokens) < 4 || tokens[0] != "OP_FALSE" || tokens[1] != "OP_RETURN" {
		return nil, errors.New("output 0 is not an inscription")
	}
	inscriptionHex := tokens[3]
	inscriptionBytes, err := hex.DecodeString(inscriptionHex)
	if err != nil {
		return nil, fmt.Errorf("failed to decode inscription: %w", err)
	}
	var inscription map[string]interface{}
	if err := json.Unmarshal(inscriptionBytes, &inscription); err != nil {
		return nil, fmt.Errorf("failed to unmarshal inscription: %w", err)
	}
	if op, ok := inscription["op"].(string); !ok || op != "redeem" {
		return nil, errors.New("inscription is not a redeem operation")
	}
	if p, ok := inscription["p"].(string); !ok || p != "asset-21" {
		return nil, errors.New("inscription protocol is not asset-21")
	}
	assetID, ok := inscription["genesis"].(string)
	if !ok {
		return nil, errors.New("missing asset ID in inscription")
	}

	// Get token record and validate
	record, err := s.storage.GetTokenRecord(ctx, assetID)
	if err != nil {
		return nil, fmt.Errorf("failed to get token record: %w", err)
	}

	// Validate amount and update supply
	amountStr, ok := inscription["amt"].(string)
	if !ok {
		return nil, errors.New("missing amount in inscription")
	}
	amount, err := strconv.ParseUint(amountStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid amount: %w", err)
	}
	if amount > record.CurrentSupply {
		return nil, errors.New("insufficient supply for burn")
	}
	newSupply := record.CurrentSupply - amount

	// Validate output 1 has deploy-chain with correct supply
	if len(tx.Outputs) < 2 {
		return nil, errors.New("burn transaction must have at least 2 outputs")
	}
	output1 := tx.Outputs[1]
	scriptASM1 := output1.LockingScript.ToASM()
	tokens1 := strings.Fields(scriptASM1)
	if len(tokens1) < 4 || tokens1[0] != "OP_FALSE" || tokens1[1] != "OP_RETURN" {
		return nil, errors.New("output 1 is not an inscription")
	}
	inscriptionHex1 := tokens1[3]
	inscriptionBytes1, err := hex.DecodeString(inscriptionHex1)
	if err != nil {
		return nil, fmt.Errorf("failed to decode inscription 1: %w", err)
	}
	var inscription1 map[string]interface{}
	if err := json.Unmarshal(inscriptionBytes1, &inscription1); err != nil {
		return nil, fmt.Errorf("failed to unmarshal inscription 1: %w", err)
	}
	if op1, ok := inscription1["op"].(string); !ok || op1 != "redeem" {
		return nil, errors.New("output 1 is not a redeem deploy-chain")
	}
	if supplyStr, ok := inscription1["currentSupply"].(string); !ok {
		return nil, errors.New("missing currentSupply in output 1")
	} else {
		expectedSupply := strconv.FormatUint(newSupply, 10)
		if supplyStr != expectedSupply {
			return nil, fmt.Errorf("invalid currentSupply in output 1: expected %s, got %s", expectedSupply, supplyStr)
		}
	}

	// Submit the transaction
	taggedBEEF := overlay.TaggedBEEF{
		Beef:   beefBytes,
		Topics: []string{assetID},
	}
	_, err = s.engine.Submit(ctx, taggedBEEF, engine.SubmitModeCurrent, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to submit: %w", err)
	}

	txid := tx.TxID().String()

	// Update record
	record.MinterHex = hex.EncodeToString(beefBytes)
	record.CurrentSupply = newSupply
	err = s.storage.UpdateTokenRecord(ctx, record)
	if err != nil {
		return nil, fmt.Errorf("failed to update token record: %w", err)
	}

	return &txid, nil
}

// GetTokenInfo gets token information
func (s *Service) GetTokenInfo(ctx context.Context, assetID string) (*engine.TokenRecord, error) {
	return s.storage.GetTokenRecord(ctx, assetID)
}
