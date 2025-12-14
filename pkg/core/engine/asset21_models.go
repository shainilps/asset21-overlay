package engine

// Asset21 models adapted for overlay

// Asset21 models adapted for overlay

type TokenOperation string
type TokenProtocol string

const (
	DEPLOY   TokenOperation = "deploy"
	MINT     TokenOperation = "mint"
	TRANSFER TokenOperation = "transfer"
	REDEEM   TokenOperation = "redeem"
)

const (
	ASSET21TAG string = "asset21"
	DEPLOYTAG  string = "deploy"
	COSIGNTAG  string = "cosign"
	METADATA   string = "metadata"
)

const (
	ASSET21PROTOCOL TokenProtocol = "asset-21"
)

// Simplified models for overlay

type TxoData struct {
	Vout     uint32         `json:"vout"`
	Tag      string         `json:"tag,omitempty"`
	Outpoint *string        `json:"outpoint,omitempty"`
	Txid     *string        `json:"txid,omitempty"`
	Data     map[string]any `json:"data,omitempty" gorm:"serializer:json"`
}

type ConcreteTxoData struct {
	Vout     uint32               `json:"vout"`
	Tag      string               `json:"tag,omitempty"`
	Outpoint *string              `json:"outpoint,omitempty"`
	Txid     *string              `json:"txid,omitempty"`
	Data     *ConcreteInscription `json:"data,omitempty" gorm:"serializer:json"`
}

type ConcreteInscription struct {
	Amount        uint64 `json:"amt"`
	Id            string `json:"genesis,omitempty"`
	Protocol      string `json:"p,omitempty"`
	Operation     string `json:"op,omitempty"`
	CurrentSupply string `json:"currentSupply,omitempty"`
}

type BaseTokenInscription struct {
	Protocol  TokenProtocol  `json:"p"`
	Operation TokenOperation `json:"op"`
	Decimal   string         `json:"dec"`
}

type DeployTokenInscription struct {
	BaseTokenInscription
	Icon          string `json:"icon"`
	Symbol        string `json:"sym"`
	CurrentSupply string `json:"currentSupply"`
}

type DeployChainInscription struct {
	BaseTokenInscription
	TokenID       string `json:"genesis"`
	Symbol        string `json:"sym"`
	CurrentSupply string `json:"currentSupply"`
}

type TransferTokenInscription struct {
	BaseTokenInscription
	TokenID string `json:"genesis"`
	Symbol  string `json:"sym"`
	Amount  string `json:"amt"`
}

// Token record for DB
type TokenRecord struct {
	AssetID        string `bson:"asset_id" json:"asset_id"`
	Symbol         string `bson:"symbol" json:"symbol"`
	RedeemAddress  string `bson:"redeem_address" json:"redeem_address"`
	GenesisTxID    string `bson:"genesis_tx_id" json:"genesis_tx_id"`
	CreatedAt      int64  `bson:"created_at" json:"created_at"`
	MinterHex      string `bson:"minter_hex" json:"minter_hex"`             // Hex of the latest minter tx
	CurrentSupply  uint64 `bson:"current_supply" json:"current_supply"`     // Current total supply
	ApproverPubKey string `bson:"approver_pub_key" json:"approver_pub_key"` // Approver pub key hex
}

// UTXO with operation flag
type Asset21UTXO struct {
	Outpoint     string `bson:"outpoint" json:"outpoint"`
	AssetID      string `bson:"asset_id" json:"asset_id"`
	Amount       uint64 `bson:"amount" json:"amount"`
	OwnerAddress string `bson:"owner_address" json:"owner_address"`
	Operation    string `bson:"operation" json:"operation"` // deploy, mint, transfer, redeem
	TxID         string `bson:"tx_id" json:"tx_id"`
	Vout         uint32 `bson:"vout" json:"vout"`
	Spent        bool   `bson:"spent" json:"spent"`
}
