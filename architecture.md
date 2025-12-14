# this is what we want to achieve

read the @architecture.md 

//md
so this is what i want to do with this whole overlay for a hackathon. there is another application which interacts with it that will be put aside for now.  
we need to build this. i have provided the entire logic of asset21 the code was from another service (not overaly) it had this permission flow and all. but we dont need it. wedont need customers, address blokcing (for now), and address freezing(for now). we need to make other thinkgs make it work. the trasnfer endpoing does what you ned todo in overlay.note that posttrasfer is what you need to addin overalyfor trasnfer logic. i htink overaly do take transastion to broadastrigh ?.i have informed every architrecture details in the readme study it and understand and make it happne. 
we do need to keep track of whate are all the topci that is been registered we dont store it in memory okay . we will keep it in db with tits recrod emtioed in the archtiecture.md and we will make another storage service uses same db but just dont add that logic to exising storage thing because its for pure another thing right . make it seperate if possible and study this plan and letme know how this may work. is htis possible

## special endpoints to issue, mint and burn token

- we need to add endpoint for deploy/issue token and save it to db collections along with the issuer's public key(why because during mint request we can verify the minter)
  after the issuing we need to create the topic manage for that token. now the each token have two sig. one is who own it and another is from the overlay itself
  why you may ask becasue every transfer(any operation) go through this topic manager itself (there can only one topic manager for single token but can be mutliple lookup service. for this
  initial version we wont need the mutli lookupo service working trhough gasp).
  the issue endpoint can be same as topic amditting api of the overlay

- since the endpoint issue register the topic manager with the extra info. now we need another enpdoint that is for mint request it validates the mint reqeust by the previously
  submitted public key of the user.

- there will be another operation called redeem. this is not simple redeem, how this works ? the issuer will give a redeem address during issuig the token,whoever want to
  redeem the token transfer the the token to the redeem address. now user can only redeem this token by another endpoint burn

- the burn endpoint gonna redeem this token which are transferred to the burn address. we need to keep the token along with the op (deploy, mint, transfer, redeem) in db so that we can do this easily

- there is another endpoint for getting all the info of the token like issuer address, redeem address, approver pubkey.
  (for now we wont be adding the chain pause and address blocking features now, we can implement these apis block, freeze and chain pause and resume only if i have time)

- these three(i think we can make it two only the mint and burn) endpoints with the asset issue and mint is specifc to this overlay (asset21). then transfer can be done with the overlay generatl function so
  this will be general overlay but also have the abiliy to issue and mint token(asset21 only), redeem and burn

- the two sig i mentioned is one is hwo own it and another is this server's public key. for ease of implemeation we will keep single priavte key and public key pair for service
  so each token deployed will hav ehte same aproverpubkey from the overlay(we can change this in next versions dont need to focus now)

- extra info is: the isuer will give data like: the owner pubkey, assetid, symbol, redeem address (can be same as issuer maybe we can say that you know choose the issuer address from
  pulic key as redeem address but its better if we have this different easy to sepeate), and we will issue and record the txid for genesis id
  the server will add a approverpubkey and issue it, and create new token record (topic manager in db ) we need to create new storeage layer for
  all the token that will be issued from the server

- now the we need to keep a flag in the token utxo store as trasnfer ,deploy, redeem, mint for trackign effectively (this logic will can get from exising asset21-serice code)

## now the transfer

- since from user's perpective transfer and redeem isn't differnet so user can do the trasnfer and redeem. the issuer can bun with this own endpoints. so we need to validate and
  provide good trasnfer endpoint that is general overlay endpoint.

- look up service will have query that can see what are the redeemeable token available in some address corresponding some assetid
  (or just tokens that are redeemable corresponding assetid)

## future plans

we can verify this operation by singaure verfication of the issuer public key

- address freeze and blacklist (only by issuer)
- chain pause and resume

## source code read guide

- read the source code for referecne
- models are not the real thing they are just for reference
- service have this request flow for everything those were for only for other service which have reqeust flow requriement due to teams managing assets
- but this overlay dont need the request flow and some parts as i mentioned in the future plans (some can be ignored)
- you need to modify the tranfer inorder to adjust to this flow
- we dont need double spending flow like we in redis.

# code peice form a server which implements the asset21 service endpoints in a overlay mannner

```go
//models files these are used by the table (theese mddesl are only for context use the overlay models for the exising operation these provide concrete information about the impleation )

package asset21model

import "github.com/lib/pq"

type Txo struct {
	Height   uint32         `json:"height"`
	Vout     uint32         `json:"vout"`
	Idx      uint64         `json:"idx"`
	Satoshis uint64         `json:"satoshis"`
	Status   string         `json:"status"`
	Outpoint *string        `json:"outpoint,omitempty" gorm:"primaryKey"`
	Script   *string        `json:"script,omitempty"`
	Spend    *string        `json:"spend,omitempty"`
	Txid     *string        `json:"txid,omitempty"`
	AssetID  *string        `json:"assetId,omitempty"`
	Owners   pq.StringArray `json:"owners,omitempty" gorm:"type:text[]" swaggerignore:"true"`
}

package asset21model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
)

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


package asset21model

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

const (
	FREEZE    string = "FREEZE"
	BLACKLIST string = "BLACKLIST"
)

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

```

```go
//service model
package asset21service

import (
	primitives "github.com/bsv-blockchain/go-sdk/primitives/ec"
	"github.com/bsv-blockchain/go-sdk/script"
	sighash "github.com/bsv-blockchain/go-sdk/transaction/sighash"
	"github.com/redis/go-redis/v9"
	protos "github.com/timechainlabs/neucronserver/internal/grpc/protos/generated"
	"github.com/timechainlabs/neucronserver/internal/services/spvwalletservice"
	"gorm.io/gorm"
)

type asset21Service struct {
	db               *gorm.DB
	redisClient      *redis.Client
	spvWalletService spvwalletservice.ISpvWalletService
	feeManagerClient protos.FeeManagerServiceClient
}

type CosignApproverTemplate struct {
	SigHashFlag sighash.Flag
	PrivateKey  *primitives.PrivateKey
	UserScript  *script.Script
}

```

```go
// service.go

package asset21service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"

	primitives "github.com/bsv-blockchain/go-sdk/primitives/ec"
	"github.com/bsv-blockchain/go-sdk/script"
	"github.com/bsv-blockchain/go-sdk/transaction"
	sighash "github.com/bsv-blockchain/go-sdk/transaction/sighash"
	"github.com/bsv-blockchain/go-sdk/transaction/template/p2pkh"
	"github.com/google/uuid"
	"github.com/lib/pq"
	assetrepo "github.com/timechainlabs/neucronserver/internal/database/postgres/asset"
	asset21repo "github.com/timechainlabs/neucronserver/internal/database/postgres/asset21"
	authrepo "github.com/timechainlabs/neucronserver/internal/database/postgres/auth"
	spvwalletrepo "github.com/timechainlabs/neucronserver/internal/database/postgres/spvwallet"
	transactionrepo "github.com/timechainlabs/neucronserver/internal/database/postgres/transaction"
	protos "github.com/timechainlabs/neucronserver/internal/grpc/protos/generated"
	"github.com/timechainlabs/neucronserver/internal/models/asset21model"
	"github.com/timechainlabs/neucronserver/internal/models/assetmodel"
	"github.com/timechainlabs/neucronserver/internal/models/transactionmodel"
	"gorm.io/gorm"
)

func (a *asset21Service) CreateAsset21Request(ctx context.Context, userID *string, teamID *string, appID *string, createAsset21RequestDetails *asset21model.CreateAsset21ApprovalDTO) (*string, error) {

	var txid *string

	if createAsset21RequestDetails.RequestDetails == nil {
		return nil, errors.New("request details must be provided")
	}

	tokenSystemConfig, err := asset21repo.GetLatestSystemConfigForSecurityToken(ctx, a.db, a.redisClient, createAsset21RequestDetails.AssetID)
	if err != nil {
		return nil, err
	}

	if tokenSystemConfig.RequestConfig == nil {
		return nil, errors.New("set the minimum threshold for approvals")
	}

	if createAsset21RequestDetails.ApprovalsRequired < tokenSystemConfig.RequestConfig.MinApproval {
		return nil, errors.New("invalid number for approval count")
	}

	if createAsset21RequestDetails.RejectionsRequired < tokenSystemConfig.RequestConfig.MinRejection {
		return nil, errors.New("invalid number for rejection count")
	}

	if createAsset21RequestDetails.State == asset21model.RequestCustomer {
		if createAsset21RequestDetails.RequestDetails.Address == nil {
			user, err := authrepo.GetUserByEmailOrUserName(ctx, a.db, createAsset21RequestDetails.RequestDetails.Email, nil)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, errors.New("pass valid address for non neucron user")
				}
				return nil, err
			}

			addresses, err := a.spvWalletService.GetWalletAddresses(ctx, user.ID, nil, nil, nil)
			if err != nil {
				return nil, err
			}
			createAsset21RequestDetails.RequestDetails.Address = &addresses[0]
		}
	}

	switch createAsset21RequestDetails.State {
	case asset21model.RequestBlacklist:
		exists, err := asset21repo.AddressStateExists(ctx, a.db, createAsset21RequestDetails.AssetID, createAsset21RequestDetails.RequestDetails.Address, "BLACKLISTED")
		if err != nil {
			return nil, err
		}

		if exists {
			return nil, errors.New("address already blacklisted")
		}

	case asset21model.RequestUnBlacklist:
		exists, err := asset21repo.AddressStateExists(ctx, a.db, createAsset21RequestDetails.AssetID, createAsset21RequestDetails.RequestDetails.Address, "BLACKLISTED")
		if err != nil {
			return nil, err
		}

		if !exists {
			return nil, errors.New("address isn't blacklisted")
		}

	case asset21model.RequestFreeze:
		exists, err := asset21repo.AddressStateExists(ctx, a.db, createAsset21RequestDetails.AssetID, createAsset21RequestDetails.RequestDetails.Address, "FREEZED")
		if err != nil {
			return nil, err
		}

		if exists {
			return nil, errors.New("address already freezed")
		}

	case asset21model.RequestUnFreeze:
		exists, err := asset21repo.AddressStateExists(ctx, a.db, createAsset21RequestDetails.AssetID, createAsset21RequestDetails.RequestDetails.Address, "FREEZED")
		if err != nil {
			return nil, err
		}

		if !exists {
			return nil, errors.New("address isn't freezed")
		}
	}

	var requestID string = uuid.New().String()
	var requestDetails asset21model.Asset21ApprovalRequest = asset21model.Asset21ApprovalRequest{
		ApprovalsRequired:  createAsset21RequestDetails.ApprovalsRequired,
		RejectionsRequired: createAsset21RequestDetails.RejectionsRequired,
		State:              createAsset21RequestDetails.State,
		Status:             "PENDING",
		AssetID:            createAsset21RequestDetails.AssetID,
		RequestID:          &requestID,
		RequestDetails:     createAsset21RequestDetails.RequestDetails,
		CreatedBy:          userID,
	}

	if teamID != nil {
		userID = nil
	}

	if requestDetails.ApprovalsRequired == 0 && tokenSystemConfig.RequestConfig.MinApproval == 0 {
		switch requestDetails.State {
		case asset21model.RequestCustomer:
			err = a.AddCustomer(ctx, userID, teamID, appID, &asset21model.Customer{
				Name:    requestDetails.RequestDetails.Name,
				AssetID: requestDetails.AssetID,
				Email:   requestDetails.RequestDetails.Email,
				Address: requestDetails.RequestDetails.Address,
			})
			if err != nil {
				return nil, err
			}

		case asset21model.RequestMint:
			txid, err = a.Mint(ctx, userID, teamID, appID, &asset21model.Asset21MintDTO{
				Amount:  requestDetails.RequestDetails.Amount,
				AssetID: requestDetails.AssetID,
				Address: requestDetails.RequestDetails.Address,
			})
			if err != nil {
				return nil, err
			}

		case asset21model.RequestRedeem:
			txid, err = a.Redeem(ctx, userID, teamID, appID, requestDetails.AssetID, requestDetails.RequestDetails.UtxoID)
			if err != nil {
				return nil, err
			}

		case asset21model.RequestFreeze:
			err = a.AddAddressState(ctx, userID, teamID, appID, requestDetails.AssetID, requestDetails.RequestDetails.Address, "FREEZED")
			if err != nil {
				return nil, err
			}

		case asset21model.RequestBlacklist:
			err = a.AddAddressState(ctx, userID, teamID, appID, requestDetails.AssetID, requestDetails.RequestDetails.Address, "BLACKLISTED")
			if err != nil {
				return nil, err
			}

		case asset21model.RequestUnFreeze:
			err = a.RemoveAddressState(ctx, userID, teamID, appID, requestDetails.AssetID, requestDetails.RequestDetails.Address, "FREEZED")
			if err != nil {
				return nil, err
			}

		case asset21model.RequestUnBlacklist:
			err = a.RemoveAddressState(ctx, userID, teamID, appID, requestDetails.AssetID, requestDetails.RequestDetails.Address, "BLACKLISTED")
			if err != nil {
				return nil, err
			}
		}

		requestDetails.Status = "APPROVED"
	}

	err = asset21repo.CreateAsset21Request(ctx, a.db, &requestDetails)
	if err != nil {
		return nil, err
	}
	return txid, err
}

func (a *asset21Service) UpdateAsset21Request(ctx context.Context, userID *string, teamID *string, appID *string, updateAsset21RequestDTO *asset21model.UpdateAsset21RequestDTO) (*string, error) {

	var txid *string

	var err error
	var dbTx = a.db.Begin()

	defer func() {
		if err != nil {
			log.Default().Printf("Error: %s\n", err.Error())

			if dbTxError := dbTx.Rollback().Error; dbTxError != nil {
				log.Default().Printf("Error: %s\n", dbTxError)
			}
		}
	}()

	if updateAsset21RequestDTO.Action == nil {
		err = errors.New("action must be provided")
		return nil, err
	}

	if teamID != nil {
		_, err = assetrepo.GetAsset21AssetByID(ctx, dbTx, nil, teamID, nil, updateAsset21RequestDTO.AssetID)
		if err != nil {
			return nil, err
		}
	} else {
		_, err = assetrepo.GetAsset21AssetByID(ctx, dbTx, userID, teamID, appID, updateAsset21RequestDTO.AssetID)
		if err != nil {
			return nil, err
		}
	}

	asset21Request, err := asset21repo.GetAsset21Request(
		ctx,
		dbTx,
		updateAsset21RequestDTO.AssetID,
		updateAsset21RequestDTO.RequestID,
	)
	if err != nil {
		return nil, err
	}

	if userID == nil || asset21Request.CreatedAt == nil {
		err = errors.New("invalid state of request")
		return nil, err
	}

	if *userID == *asset21Request.CreatedBy {
		err = errors.New("request raiser cant perform this operation")
		return nil, err

	}

	if asset21Request.ApprovalsRequired == asset21Request.CurrentApprovals ||
		asset21Request.RejectionsRequired == asset21Request.CurrentRejections {
		err = errors.New("request is already processed")
		return nil, err
	}

	userDetails, err := authrepo.GetUserByID(ctx, dbTx, userID)
	if err != nil {
		return nil, err
	}

	switch *updateAsset21RequestDTO.Action {
	case "APPROVE":
		asset21Request.CurrentApprovals++
		asset21Request.Approvers = append(asset21Request.Approvers, asset21model.ActorList{UserID: userID, Email: userDetails.Email, Name: userDetails.FullName})

	case "REJECT":
		asset21Request.CurrentRejections++
		asset21Request.Rejectors = append(asset21Request.Rejectors, asset21model.ActorList{UserID: userID, Email: userDetails.Email, Name: userDetails.FullName})

	default:
		err = errors.New("wrong action provided")
		return nil, err
	}

	if teamID != nil {
		userID = nil
	}

	if asset21Request.ApprovalsRequired == asset21Request.CurrentApprovals {
		switch asset21Request.State {
		case asset21model.RequestCustomer:
			err = a.AddCustomer(ctx, userID, teamID, appID, &asset21model.Customer{
				AssetID: asset21Request.AssetID,
				Email:   asset21Request.RequestDetails.Email,
				Address: asset21Request.RequestDetails.Address,
			})
			if err != nil {
				return nil, err
			}

		case asset21model.RequestMint:
			txid, err = a.Mint(ctx, userID, teamID, appID, &asset21model.Asset21MintDTO{
				Amount:  asset21Request.RequestDetails.Amount,
				AssetID: asset21Request.AssetID,
				Address: asset21Request.RequestDetails.Address,
			})
			if err != nil {
				return nil, err
			}

		case asset21model.RequestRedeem:
			txid, err = a.Redeem(ctx, userID, teamID, appID, asset21Request.AssetID, asset21Request.RequestDetails.UtxoID)
			if err != nil {
				return nil, err
			}

		case asset21model.RequestFreeze:
			err = a.AddAddressState(ctx, userID, teamID, appID, asset21Request.AssetID, asset21Request.RequestDetails.Address, "FREEZED")
			if err != nil {
				return nil, err
			}

		case asset21model.RequestBlacklist:
			err = a.AddAddressState(ctx, userID, teamID, appID, asset21Request.AssetID, asset21Request.RequestDetails.Address, "BLACKLISTED")
			if err != nil {
				return nil, err
			}

		case asset21model.RequestUnFreeze:
			err = a.RemoveAddressState(ctx, userID, teamID, appID, asset21Request.AssetID, asset21Request.RequestDetails.Address, "FREEZED")
			if err != nil {
				return nil, err
			}

		case asset21model.RequestUnBlacklist:
			err = a.RemoveAddressState(ctx, userID, teamID, appID, asset21Request.AssetID, asset21Request.RequestDetails.Address, "BLACKLISTED")
			if err != nil {
				return nil, err
			}
		}

		asset21Request.Status = "APPROVED"
	}

	if asset21Request.RejectionsRequired == asset21Request.CurrentRejections {
		asset21Request.Status = "REJECTED"
	}

	err = asset21repo.UpdateAsset21Request(ctx, dbTx, asset21Request)
	if err != nil {
		return nil, err
	}

	err = dbTx.Commit().Error
	if err != nil {
		return nil, err
	}

	return txid, nil
}

func (a *asset21Service) GetAllAsset21Requests(ctx context.Context, userID *string, teamID *string, appID *string, assetID *string, state asset21model.RequestState, status string,
	pageNumber int, pageSize int) ([]asset21model.Asset21ApprovalRequest, error) {

	_, err := assetrepo.GetAsset21AssetByID(ctx, a.db, userID, teamID, appID, assetID)
	if err != nil {
		return nil, err
	}

	return asset21repo.GetAllAsset21Requests(ctx, a.db, assetID, state, status, pageNumber, pageSize)
}

func (a *asset21Service) Transfer(ctx context.Context, userID *string, teamID *string, appID *string, walletID *string, assetID *string,
	tokenTransferDTO []assetmodel.Asset21TransferDTO,
) (*string, error) {

	if walletID == nil {
		wallet, err := spvwalletrepo.GetDefaultWallet(ctx, a.db, userID, teamID, appID)
		if err != nil {
			return nil, err
		}

		walletID = wallet.WalletID

	} else {
		_, err := spvwalletrepo.GetWallet(ctx, a.db, walletID, userID, teamID, appID)
		if err != nil {
			return nil, err
		}
	}

	tokenSystemConfig, err := asset21repo.GetLatestSystemConfigForSecurityToken(ctx, a.db, a.redisClient, assetID)
	if err != nil {
		return nil, err
	}

	if tokenSystemConfig.Paused {
		return nil, errors.New("chain is paused")
	}

	approverPubKey, err := primitives.PublicKeyFromString(*tokenSystemConfig.Approver)
	if err != nil {
		return nil, err
	}

	destinations, err := spvwalletrepo.GetWalletDestinations(ctx, a.db, walletID, userID, teamID, appID)
	if err != nil {
		return nil, err
	}

	var tokenTransaction *transaction.Transaction = transaction.NewTransaction()
	var outputAddresses []string = make([]string, 0, len(tokenTransferDTO))
	var totalTransferAmt uint64

	for _, dto := range tokenTransferDTO {
		address, err := script.NewAddressFromString(*dto.Address)
		if err != nil {
			return nil, err
		}

		lockingScript, err := lock(address, approverPubKey)
		if err != nil {
			return nil, err
		}

		transferInscription, err := createTransferInscription(tokenSystemConfig, dto.Amount)
		if err != nil {
			return nil, err
		}

		err = inscribeAsset21(tokenTransaction, lockingScript, transferInscription)
		if err != nil {
			return nil, err
		}

		totalTransferAmt += dto.Amount
		outputAddresses = append(outputAddresses, address.AddressString)
	}

	var inputAddresses []string = make([]string, 0)
	var totalInputAmount uint64
	var actualTransferAmt uint64

outer:
	for _, destination := range destinations {
		txos, err := asset21repo.GetAllUTXOs(ctx, a.db, assetID, tokenSystemConfig.Approver, pq.StringArray{*destination.Address})
		if err != nil {
			return nil, err
		}

		if len(txos) != 0 {
			inputAddresses = append(inputAddresses, *destination.Address)
		}

	inner:
		for _, txo := range txos {
			if txo.Data == nil || txo.Data.Asset21 == nil || txo.Txid == nil ||
				txo.Script == nil || txo.Data.Asset21.Amt == 0 {
				continue
			}

			totalInputAmount += txo.Data.Asset21.Amt

			privateKey, err := primitives.PrivateKeyFromWif(*destination.Wif)
			if err != nil {
				return nil, err
			}

			sighashFlags := sighash.ForkID | sighash.All | sighash.AnyOneCanPay
			unlockingScriptTemplate, err := p2pkh.Unlock(privateKey, &sighashFlags)
			if err != nil {
				return nil, err
			}

			err = tokenTransaction.AddInputFrom(
				*txo.Txid,
				uint32(txo.Vout),
				*txo.Script,
				uint64(txo.Satoshis),
				unlockingScriptTemplate,
			)
			if err != nil {
				return nil, err
			}

			if totalInputAmount >= totalTransferAmt {
				for _, dto := range tokenTransferDTO {
					if slices.Contains(inputAddresses, *dto.Address) {
						continue
					} else {
						actualTransferAmt += dto.Amount
					}
				}

				for _, fee := range tokenSystemConfig.Fees {
					if actualTransferAmt >= fee.MinAmt && actualTransferAmt <= fee.MaxAmt {
						if (totalInputAmount - totalTransferAmt) > fee.Fee {
							feeAddress, err := script.NewAddressFromString(*tokenSystemConfig.FeeAddress)
							if err != nil {
								return nil, err
							}

							feeLockingScript, err := lock(feeAddress, approverPubKey)
							if err != nil {
								return nil, err
							}

							feeInscription, err := createTransferInscription(tokenSystemConfig, fee.Fee)
							if err != nil {
								return nil, err
							}

							err = inscribeAsset21(tokenTransaction, feeLockingScript, feeInscription)
							if err != nil {
								return nil, err
							}

							changeAddress, err := script.NewAddressFromString(*destination.Address)
							if err != nil {
								return nil, err
							}

							changeLockingScript, err := lock(changeAddress, approverPubKey)
							if err != nil {
								return nil, err
							}

							changeInscription, err := createTransferInscription(tokenSystemConfig, (totalInputAmount - totalTransferAmt - fee.Fee))
							if err != nil {
								return nil, err
							}

							err = inscribeAsset21(tokenTransaction, changeLockingScript, changeInscription)
							if err != nil {
								return nil, err
							}

							break outer
						} else if (totalInputAmount - totalTransferAmt) == fee.Fee {
							feeAddress, err := script.NewAddressFromString(*tokenSystemConfig.FeeAddress)
							if err != nil {
								return nil, err
							}

							feeLockingScript, err := lock(feeAddress, approverPubKey)
							if err != nil {
								return nil, err
							}

							feeInscription, err := createTransferInscription(tokenSystemConfig, fee.Fee)
							if err != nil {
								return nil, err
							}

							err = inscribeAsset21(tokenTransaction, feeLockingScript, feeInscription)
							if err != nil {
								return nil, err
							}

							break outer
						} else {
							actualTransferAmt = 0

							continue inner
						}
					}
				}

				if (totalInputAmount - totalTransferAmt) > 0 {
					changeAddress, err := script.NewAddressFromString(*destination.Address)
					if err != nil {
						return nil, err
					}

					changeLockingScript, err := lock(changeAddress, approverPubKey)
					if err != nil {
						return nil, err
					}

					changeInscription, err := createTransferInscription(tokenSystemConfig, (totalInputAmount - totalTransferAmt))
					if err != nil {
						return nil, err
					}

					err = inscribeAsset21(tokenTransaction, changeLockingScript, changeInscription)
					if err != nil {
						return nil, err
					}

					break outer
				}
			}
		}
	}

	if totalInputAmount < totalTransferAmt {
		return nil, errors.New("insufficient mnee balance")
	}

	err = tokenTransaction.Sign()
	if err != nil {
		return nil, err
	}

	return a.ProcessTransfer(ctx, assetID, tokenTransaction.Bytes())
}

func (a *asset21Service) Register(ctx context.Context, userID *string, teamID *string, appID *string, createTokenDTO *assetmodel.CreateAsset21DTO) (*string, error) {

	var err error
	var dbTx *gorm.DB = a.db.Begin()

	defer func() {
		if err != nil {
			log.Default().Printf("Error: %s\n", err.Error())

			if dbTxError := dbTx.Rollback().Error; dbTxError != nil {
				log.Default().Printf("Error: %s\n", dbTxError)
			}
		}
	}()

	if createTokenDTO.WalletID == nil {
		wallet, err := spvwalletrepo.GetDefaultWallet(ctx, dbTx, userID, teamID, appID)
		if err != nil {
			return nil, err
		}

		createTokenDTO.WalletID = wallet.WalletID

	} else {
		_, err = spvwalletrepo.GetWallet(ctx, dbTx, createTokenDTO.WalletID, userID, teamID, appID)
		if err != nil {
			return nil, err
		}
	}

	if createTokenDTO.TokenDetail != nil {
		if len(createTokenDTO.TokenDetail.FeeStructure) != 0 {
			for _, fee := range createTokenDTO.TokenDetail.FeeStructure {
				if fee.Fee == 0 {
					return nil, errors.New("fee cannot be set 0 explicitely")
				}
			}
		}
	}

	var assetID string = uuid.New().String()

	var asset assetmodel.Asset
	asset.SetAsset(createTokenDTO.AssetName, assetmodel.SECURITY, createTokenDTO.Symbol, createTokenDTO.ImageUrl, 0, assetmodel.ORDINAL,
		assetmodel.AssetStatusDrafted, createTokenDTO.LegalTerm, &assetID, createTokenDTO.WalletID, userID, teamID, appID, createTokenDTO.TokenDetail)

	err = assetrepo.RegisterAsset(ctx, dbTx, &asset)
	if err != nil {
		return nil, err
	}

	err = dbTx.Commit().Error
	if err != nil {
		return nil, err
	}

	return &assetID, nil
}

func (a *asset21Service) Deploy(ctx context.Context, userID *string, teamID *string, appID *string, assetID *string) (*string, error) {

	var err error
	var dbTx *gorm.DB = a.db.Begin()

	defer func() {
		if err != nil {
			log.Default().Printf("Error: %s\n", err.Error())

			if dbTxError := dbTx.Rollback().Error; dbTxError != nil {
				log.Default().Printf("Error: %s\n", dbTxError)
			}
		}
	}()

	asset, err := assetrepo.GetAsset21AssetByID(ctx, dbTx, userID, teamID, appID, assetID)
	if err != nil {
		return nil, err
	}

	if asset.Symbol == nil || asset.TokenDetail == nil || asset.TokenDetail.Icon == nil {
		return nil, errors.New("asset must be properly configured")
	}

	var inscription asset21model.DeployTokenInscription = asset21model.DeployTokenInscription{
		BaseTokenInscription: asset21model.BaseTokenInscription{
			Protocol:  asset21model.ASSET21PROTOCOL,
			Operation: asset21model.DEPLOY,
			Decimal:   fmt.Sprintf("%d", asset.TokenDetail.Decimal),
		},
		Icon:          *asset.TokenDetail.Icon,
		Symbol:        *asset.Symbol,
		CurrentSupply: fmt.Sprintf("%d", 0),
	}

	var deployTransaction *transaction.Transaction = transaction.NewTransaction()

	inscriptionSerialized, err := json.Marshal(&inscription)
	if err != nil {
		return nil, err
	}

	minterDestination, err := a.spvWalletService.CreateDestination(ctx, userID, teamID, appID, asset.WalletID)
	if err != nil {
		return nil, err
	}

	tokenApproverAddress, err := script.NewAddressFromString(*minterDestination.Address)
	if err != nil {
		return nil, err
	}

	lockingScript, err := p2pkh.Lock(tokenApproverAddress)
	if err != nil {
		return nil, err
	}

	err = inscribeAsset21(deployTransaction, lockingScript, inscriptionSerialized)
	if err != nil {
		return nil, err
	}

	initialHex, err := deployTransaction.EFHex()
	if err != nil {
		return nil, err
	}

	response, err := a.feeManagerClient.FundAndBroadcast(context.Background(), &protos.FeeServiceRequest{InputSatoshis: 0, Txhex: &initialHex})
	if err != nil {
		return nil, err
	}

	asset.Status = assetmodel.AssetStatusDeployed

	err = assetrepo.UpdateAsset(context.Background(), dbTx, asset.ConvertToAsset())
	if err != nil {
		return nil, err
	}

	finalTx, err := transaction.NewTransactionFromHex(response.Data["txhex"])
	if err != nil {
		return nil, err
	}

	err = recordTxInDB(finalTx, a.db, assetID)
	if err != nil {
		return nil, err
	}

	var finalHex string = response.Data["txhex"]
	var finalTxID string = finalTx.TxID().String()
	var tokenID string = finalTxID + fmt.Sprintf("_%d", 0)

	approverDestination, err := a.spvWalletService.CreateDestination(ctx, userID, teamID, appID, asset.WalletID)
	if err != nil {
		return nil, err
	}

	burnDestination, err := a.spvWalletService.CreateDestination(ctx, userID, teamID, appID, asset.WalletID)
	if err != nil {
		return nil, err
	}

	feeDestination, err := a.spvWalletService.CreateDestination(ctx, userID, teamID, appID, asset.WalletID)
	if err != nil {
		return nil, err
	}

	var tokenConfig asset21model.SystemConfig = asset21model.SystemConfig{
		Paused:        false,
		Decimals:      asset.TokenDetail.Decimal,
		Symbol:        asset.Symbol,
		Approver:      approverDestination.Pubkey,
		FeeAddress:    feeDestination.Address,
		BurnAddress:   burnDestination.Address,
		MintAddress:   minterDestination.Address,
		MinterHex:     &finalHex,
		TokenId:       &tokenID,
		AssetID:       assetID,
		Fees:          asset.TokenDetail.FeeStructure,
		RequestConfig: asset.TokenDetail.RequestConfig,
	}

	err = asset21repo.CreateSystemConfigForSecurityToken(context.Background(), dbTx, &tokenConfig)
	if err != nil {
		return nil, err
	}

	err = transactionrepo.CreateTransaction(context.Background(), dbTx, &transactionmodel.Transaction{
		Txid:  &finalTxID,
		Txhex: &finalHex,
	})
	if err != nil {
		return nil, err
	}

	err = dbTx.Commit().Error
	if err != nil {
		return nil, err
	}

	return &finalTxID, nil
}

func (a *asset21Service) Mint(ctx context.Context, userID *string, teamID *string, appID *string, mintDTO *asset21model.Asset21MintDTO) (*string, error) {

	var err error
	var dbTx *gorm.DB = a.db.Begin()

	defer func() {
		if err != nil {
			log.Default().Printf("Error: %s\n", err.Error())

			if dbTxError := dbTx.Rollback().Error; dbTxError != nil {
				log.Default().Printf("Error: %s\n", dbTxError)
			}
		}
	}()

	tokenSystemConfig, err := asset21repo.GetLatestSystemConfigForSecurityToken(ctx, dbTx, a.redisClient, mintDTO.AssetID)
	if err != nil {
		return nil, err
	}

	if tokenSystemConfig.Paused {
		return nil, errors.New("chain is paused")
	}

	oldMinterTx, err := transaction.NewTransactionFromHex(*tokenSystemConfig.MinterHex)
	if err != nil {
		return nil, err
	}

	currentSupply, err := a.extractDeployTxoData(
		ctx, fmt.Sprintf("%s_%d", oldMinterTx.TxID().String(), len(oldMinterTx.Outputs)-1),
	)
	if err != nil {
		return nil, err
	}

	minterDestination, err := spvwalletrepo.GetWalletDestinationByAddress(ctx, dbTx, tokenSystemConfig.MintAddress)
	if err != nil {
		return nil, err
	}

	minterPrivKey, err := primitives.PrivateKeyFromWif(*minterDestination.Wif)
	if err != nil {
		return nil, err
	}

	approverPubKey, err := primitives.PublicKeyFromString(*tokenSystemConfig.Approver)
	if err != nil {
		return nil, err
	}

	var newMinterTx *transaction.Transaction = transaction.NewTransaction()

	address, err := script.NewAddressFromString(*mintDTO.Address)
	if err != nil {
		return nil, err
	}

	transferLockingScript, err := lock(address, approverPubKey)
	if err != nil {
		return nil, err
	}

	transferInscription, err := createTransferInscription(tokenSystemConfig, mintDTO.Amount)
	if err != nil {
		return nil, err
	}

	err = inscribeAsset21(newMinterTx, transferLockingScript, transferInscription)
	if err != nil {
		return nil, err
	}

	minterAddress, err := script.NewAddressFromString(*tokenSystemConfig.MintAddress)
	if err != nil {
		return nil, err
	}

	deployLockingScript, err := p2pkh.Lock(minterAddress)
	if err != nil {
		return nil, err
	}

	deployChainInscription, err := createDeployChainInscription(
		tokenSystemConfig,
		asset21model.MINT,
		(currentSupply + mintDTO.Amount),
	)
	if err != nil {
		return nil, err
	}

	err = inscribeAsset21(newMinterTx, deployLockingScript, deployChainInscription)
	if err != nil {
		return nil, err
	}

	sighashFlags := sighash.ForkID | sighash.All | sighash.AnyOneCanPay
	mintTxoUnlockingScriptTemplate, err := p2pkh.Unlock(minterPrivKey, &sighashFlags)
	if err != nil {
		return nil, err
	}

	err = newMinterTx.AddInputFrom(
		oldMinterTx.TxID().String(),
		uint32(len(oldMinterTx.Outputs)-1),
		oldMinterTx.Outputs[uint32(len(oldMinterTx.Outputs)-1)].LockingScript.String(),
		oldMinterTx.Outputs[uint32(len(oldMinterTx.Outputs)-1)].Satoshis,
		mintTxoUnlockingScriptTemplate,
	)
	if err != nil {
		return nil, err
	}

	err = a.postProcessInputs(ctx, mintDTO.AssetID, newMinterTx)
	if err != nil {
		return nil, err
	}

	err = newMinterTx.Sign()
	if err != nil {
		return nil, err
	}

	initialHex, err := newMinterTx.EFHex()
	if err != nil {
		return nil, err
	}

	response, err := a.feeManagerClient.FundAndBroadcast(context.Background(), &protos.FeeServiceRequest{
		InputSatoshis: oldMinterTx.Outputs[uint32(len(oldMinterTx.Outputs)-1)].Satoshis,
		Txhex:         &initialHex,
	})
	if err != nil {
		return nil, err
	}

	finalMintTx, err := transaction.NewTransactionFromHex(response.Data["txhex"])
	if err != nil {
		return nil, err
	}

	err = recordTxInDB(finalMintTx, a.db, mintDTO.AssetID)
	if err != nil {
		return nil, err
	}

	var finalHex string = response.Data["txhex"]
	var finalTxID string = finalMintTx.TxID().String()

	tokenSystemConfig.MinterHex = &finalHex

	err = asset21repo.UpdateLatestSystemConfigForSecurityToken(context.Background(), dbTx, a.redisClient, tokenSystemConfig)
	if err != nil {
		return nil, err
	}

	err = transactionrepo.CreateTransaction(context.Background(), dbTx, &transactionmodel.Transaction{
		Txid:  &finalTxID,
		Txhex: &finalHex,
	})
	if err != nil {
		return nil, err
	}

	err = dbTx.Commit().Error
	if err != nil {
		return nil, err
	}

	return &finalTxID, nil
}

func (a *asset21Service) ProcessTransfer(ctx context.Context, assetID *string, txBytes []byte) (*string, error) {

	var err error
	var dbTx *gorm.DB = a.db.Begin()

	defer func() {
		if err != nil {
			log.Default().Printf("Error: %s\n", err.Error())

			if dbTxError := dbTx.Rollback().Error; dbTxError != nil {
				log.Default().Printf("Error: %s\n", dbTxError)
			}
		}
	}()

	tokenSystemConfig, err := asset21repo.GetLatestSystemConfigForSecurityToken(ctx, dbTx, a.redisClient, assetID)
	if err != nil {
		return nil, err
	}

	if tokenSystemConfig.Paused {
		return nil, errors.New("chain is paused")
	}

	if txBytes == nil {
		return nil, errors.New("rawtx must be provided")
	}

	transferTx, err := transaction.NewTransactionFromBytes(txBytes)
	if err != nil {
		return nil, err
	}

	approverDestination, err := spvwalletrepo.GetWalletDestinationByPubKey(ctx, dbTx, tokenSystemConfig.Approver)
	if err != nil {
		return nil, err
	}

	approverPrivKey, err := primitives.PrivateKeyFromWif(*approverDestination.Wif)
	if err != nil {
		return nil, err
	}

	totalIpAmt, inputAddresses, err := a.processTransferInputs(
		ctx,
		assetID,
		approverPrivKey,
		tokenSystemConfig.Approver,
		transferTx.Inputs,
	)
	if err != nil {
		return nil, err
	}

	totalOpAmt, totalFeeAmt, totalTransferAmt, err := a.processTransferOutputs(
		ctx,
		assetID,
		inputAddresses,
		transferTx.Outputs,
		tokenSystemConfig,
	)
	if err != nil {
		return nil, err
	}

	err = validateTransferMneeAmount(
		totalIpAmt,
		totalOpAmt,
		totalTransferAmt,
		totalFeeAmt,
		slices.Contains(inputAddresses, (*tokenSystemConfig.BurnAddress)),
		tokenSystemConfig,
	)
	if err != nil {
		return nil, err
	}

	err = a.postProcessInputs(ctx, assetID, transferTx)
	if err != nil {
		return nil, err
	}

	err = transferTx.Sign()
	if err != nil {
		return nil, err
	}

	initialHex, err := transferTx.EFHex()
	if err != nil {
		return nil, err
	}

	response, err := a.feeManagerClient.FundAndBroadcast(context.Background(), &protos.FeeServiceRequest{
		InputSatoshis: uint64(len(transferTx.Inputs)),
		Txhex:         &initialHex,
	})
	if err != nil {
		return nil, err
	}

	finalTransferTx, err := transaction.NewTransactionFromHex(response.Data["txhex"])
	if err != nil {
		return nil, err
	}

	err = recordTxInDB(finalTransferTx, a.db, assetID)
	if err != nil {
		return nil, err
	}

	var finalHex string = response.Data["txhex"]
	var finalTxID string = finalTransferTx.TxID().String()

	err = transactionrepo.CreateTransaction(context.Background(), dbTx, &transactionmodel.Transaction{
		Txid:  &finalTxID,
		Txhex: &finalHex,
	})
	if err != nil {
		return nil, err
	}

	err = dbTx.Commit().Error
	if err != nil {
		return nil, err
	}

	return &finalTxID, nil
}

func (a *asset21Service) Redeem(ctx context.Context, userID *string, teamID *string, appID *string, assetID *string, outpoint *string) (*string, error) {

	var err error
	var dbTx *gorm.DB = a.db.Begin()

	defer func() {
		if err != nil {
			log.Default().Printf("Error: %s\n", err.Error())

			if dbTxError := dbTx.Rollback().Error; dbTxError != nil {
				log.Default().Printf("Error: %s\n", dbTxError)
			}
		}
	}()

	asset, err := assetrepo.GetAsset21AssetByID(ctx, dbTx, userID, teamID, appID, assetID)
	if err != nil {
		return nil, err
	}

	if asset.Status != assetmodel.AssetStatusDeployed {
		return nil, errors.New("asset must be deployed first to redeem")
	}

	tokenSystemConfig, err := asset21repo.GetLatestSystemConfigForSecurityToken(ctx, dbTx, a.redisClient, assetID)
	if err != nil {
		return nil, err
	}

	if tokenSystemConfig.Paused {
		return nil, errors.New("chain is paused")
	}

	redeemUtxo, err := asset21repo.GetTxo(ctx, dbTx, outpoint)
	if err != nil {
		return nil, err
	}

	if !slices.Contains(redeemUtxo.Owners, *tokenSystemConfig.BurnAddress) {
		return nil, errors.New("outpoint must be owned by the burn address of the particular security asset")
	}

	redeemDestination, err := spvwalletrepo.GetWalletDestinationByAddress(ctx, dbTx, tokenSystemConfig.BurnAddress)
	if err != nil {
		return nil, err
	}

	burnPrivKey, err := primitives.PrivateKeyFromWif(*redeemDestination.Wif)
	if err != nil {
		return nil, err
	}

	redeemSighashFlags := sighash.ForkID | sighash.None | sighash.AnyOneCanPay
	redeemUtxoUnlockingScriptTemplate, err := p2pkh.Unlock(burnPrivKey, &redeemSighashFlags)
	if err != nil {
		return nil, err
	}

	sighashFlags := sighash.ForkID | sighash.All | sighash.AnyOneCanPay

	var redeemTx *transaction.Transaction = transaction.NewTransaction()

	err = redeemTx.AddInputFrom(
		*redeemUtxo.Txid,
		uint32(redeemUtxo.Vout),
		*redeemUtxo.Script,
		redeemUtxo.Satoshis,
		redeemUtxoUnlockingScriptTemplate,
	)
	if err != nil {
		return nil, err
	}

	err = redeemTx.Sign()
	if err != nil {
		return nil, err
	}

	approverDestination, err := spvwalletrepo.GetWalletDestinationByPubKey(ctx, dbTx, tokenSystemConfig.Approver)
	if err != nil {
		return nil, err
	}

	approverPrivKey, err := primitives.PrivateKeyFromWif(*approverDestination.Wif)
	if err != nil {
		return nil, err
	}

	redeemUnlockingScriptTemplate, err := approverUnlock(
		approverPrivKey,
		redeemTx.Inputs[0].UnlockingScript,
		sighashFlags,
	)
	if err != nil {
		return nil, err
	}

	redeemTx.Inputs[0].UnlockingScriptTemplate = redeemUnlockingScriptTemplate

	oldMinterTx, err := transaction.NewTransactionFromHex(*tokenSystemConfig.MinterHex)
	if err != nil {
		return nil, err
	}

	currentSupply, err := a.extractDeployTxoData(
		ctx, fmt.Sprintf("%s_%d", oldMinterTx.TxID().String(), len(oldMinterTx.Outputs)-1),
	)
	if err != nil {
		return nil, err
	}

	minterDestination, err := spvwalletrepo.GetWalletDestinationByAddress(ctx, dbTx, tokenSystemConfig.MintAddress)
	if err != nil {
		return nil, err
	}

	minterPrivKey, err := primitives.PrivateKeyFromWif(*minterDestination.Wif)
	if err != nil {
		return nil, err
	}

	minterUnlockingScriptTemplate, err := p2pkh.Unlock(minterPrivKey, &sighashFlags)
	if err != nil {
		return nil, err
	}

	err = redeemTx.AddInputFrom(
		oldMinterTx.TxID().String(),
		uint32(len(oldMinterTx.Outputs)-1),
		oldMinterTx.Outputs[uint32(len(oldMinterTx.Outputs)-1)].LockingScript.String(),
		oldMinterTx.Outputs[uint32(len(oldMinterTx.Outputs)-1)].Satoshis,
		minterUnlockingScriptTemplate,
	)
	if err != nil {
		return nil, err
	}

	minterAddress, err := script.NewAddressFromString(*tokenSystemConfig.MintAddress)
	if err != nil {
		return nil, err
	}

	deployChainLockingScript, err := p2pkh.Lock(minterAddress)
	if err != nil {
		return nil, err
	}

	deployChainInscription, err := createDeployChainInscription(
		tokenSystemConfig,
		asset21model.REDEEM,
		(currentSupply - redeemUtxo.Data.Asset21.Amt),
	)
	if err != nil {
		return nil, err
	}

	err = inscribeAsset21(redeemTx, deployChainLockingScript, deployChainInscription)
	if err != nil {
		return nil, err
	}

	err = a.postProcessInputs(ctx, assetID, redeemTx)
	if err != nil {
		return nil, err
	}

	err = redeemTx.Sign()
	if err != nil {
		return nil, err
	}

	initialHex, err := redeemTx.EFHex()
	if err != nil {
		return nil, err
	}

	response, err := a.feeManagerClient.FundAndBroadcast(context.Background(), &protos.FeeServiceRequest{
		InputSatoshis: uint64(len(redeemTx.Inputs)),
		Txhex:         &initialHex,
	})
	if err != nil {
		return nil, err
	}

	finalRedeemTx, err := transaction.NewTransactionFromHex(response.Data["txhex"])
	if err != nil {
		return nil, err
	}

	err = recordTxInDB(finalRedeemTx, a.db, asset.AssetID)
	if err != nil {
		return nil, err
	}

	var finalHex string = response.Data["txhex"]
	var finalTxID string = finalRedeemTx.TxID().String()

	tokenSystemConfig.MinterHex = &finalHex

	err = asset21repo.UpdateLatestSystemConfigForSecurityToken(context.Background(), dbTx, a.redisClient, tokenSystemConfig)
	if err != nil {
		return nil, err
	}

	err = transactionrepo.CreateTransaction(context.Background(), dbTx, &transactionmodel.Transaction{
		Txid:  &finalTxID,
		Txhex: &finalHex,
	})
	if err != nil {
		return nil, err
	}

	err = dbTx.Commit().Error
	if err != nil {
		return nil, err
	}

	return &finalTxID, nil
}

func (a *asset21Service) AddAddressState(ctx context.Context, userID *string, teamID *string, appID *string, assetID *string, address *string,
	state string) error {

	if address == nil {
		return errors.New("address is nil")
	}

	_, err := assetrepo.GetAsset21AssetByID(ctx, a.db, userID, teamID, appID, assetID)
	if err != nil {
		return err
	}

	return asset21repo.AddAddressState(ctx, a.db, assetID, address, state)
}

func (a *asset21Service) GetAddressesState(ctx context.Context, assetID *string) ([]asset21model.AddressState, error) {

	return asset21repo.GetAddressesState(ctx, a.db, assetID)
}

func (a *asset21Service) RemoveAddressState(ctx context.Context, userID *string, teamID *string, appID *string, assetID *string, address *string, state string) error {

	if address == nil {
		return errors.New("address is nil")
	}

	_, err := assetrepo.GetAsset21AssetByID(ctx, a.db, userID, teamID, appID, assetID)
	if err != nil {
		return err
	}

	return asset21repo.RemoveAddressStates(ctx, a.db, assetID, address, state)
}

func (a *asset21Service) Sync(ctx context.Context, assetID *string, from int, limit int) ([]asset21model.SyncTransaction, error) {

	return asset21repo.Sync(ctx, a.db, assetID, from, limit)
}

func (a *asset21Service) SyncAddresses(ctx context.Context, assetID *string, addresses pq.StringArray, from int, limit int, order string) ([]asset21model.SyncTransaction, error) {

	return asset21repo.SyncAddresses(ctx, a.db, assetID, addresses, from, limit, order)
}

func (a *asset21Service) GetAllUTXOs(ctx context.Context, assetID *string, addresses pq.StringArray) ([]asset21model.TokenTxo, error) {

	tokenSystemConfig, err := asset21repo.GetLatestSystemConfigForSecurityToken(ctx, a.db, a.redisClient, assetID)
	if err != nil {
		return nil, err
	}

	return asset21repo.GetAllUTXOs(ctx, a.db, assetID, tokenSystemConfig.Approver, addresses)
}

func (a *asset21Service) GetUTXOs(ctx context.Context, assetID *string, addresses pq.StringArray, pageNumber int, pageSize int,
	order string) ([]asset21model.TokenTxo, error) {

	tokenSystemConfig, err := asset21repo.GetLatestSystemConfigForSecurityToken(ctx, a.db, a.redisClient, assetID)
	if err != nil {
		return nil, err
	}

	return asset21repo.GetUTXOs(ctx, a.db, assetID, tokenSystemConfig.Approver, addresses, pageNumber, pageSize, order)
}

func (a *asset21Service) FetchBalances(ctx context.Context, assetID *string, addresses pq.StringArray) ([]asset21model.BalanceData, error) {

	return asset21repo.FetchBalances(ctx, a.db, assetID, addresses)
}

func (a *asset21Service) GetTxo(ctx context.Context, outpoint *string) (*asset21model.TokenTxo, error) {

	return asset21repo.GetTxo(ctx, a.db, outpoint)
}

func (a *asset21Service) GetConfig(ctx context.Context, assetID *string) (*asset21model.SystemConfig, error) {

	config, err := asset21repo.GetLatestSystemConfigForSecurityToken(ctx, a.db, a.redisClient, assetID)
	if err != nil {
		return nil, err
	}

	return config, nil
}

func (a *asset21Service) AddCustomer(ctx context.Context, userID *string, teamID *string, appID *string,
	customerDTO *asset21model.Customer) error {

	_, err := assetrepo.GetAsset21AssetByID(ctx, a.db, userID, teamID, appID, customerDTO.AssetID)
	if err != nil {
		return err
	}

	return asset21repo.CreateCustomerEntry(ctx, a.db, customerDTO)
}

func (a *asset21Service) GetAllCustomers(ctx context.Context, userID *string, teamID *string, appID *string, assetID *string) ([]asset21model.CustomerResponseDTO, error) {

	_, err := assetrepo.GetAsset21AssetByID(ctx, a.db, userID, teamID, appID, assetID)
	if err != nil {
		return nil, err
	}

	return asset21repo.GetAllCustomers(ctx, a.db, assetID)
}
```

```go
//internals.go (which are used by the main service)
package asset21service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	primitives "github.com/bsv-blockchain/go-sdk/primitives/ec"
	"github.com/bsv-blockchain/go-sdk/script"
	"github.com/bsv-blockchain/go-sdk/transaction"
	sighash "github.com/bsv-blockchain/go-sdk/transaction/sighash"
	asset21repo "github.com/timechainlabs/neucronserver/internal/database/postgres/asset21"
	"github.com/timechainlabs/neucronserver/internal/models/asset21model"
	redisclient "github.com/timechainlabs/neucronserver/internal/redis"
)

func (a *asset21Service) isFreezed(ctx context.Context, assetID *string, address *string) (bool, error) {

	var count int64

	err := a.db.WithContext(ctx).Table("addresses_state").Where("asset_id = ? AND address = ? AND state = 'FREEZED'", assetID, address).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (a *asset21Service) isBlacklisted(ctx context.Context, assetID *string, address *string) (bool, error) {

	var count int64

	err := a.db.WithContext(ctx).Table("addresses_state").Where("asset_id = ? AND address = ? AND state = 'BLACKLISTED'", assetID, address).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (a *asset21Service) postProcessInputs(ctx context.Context, assetID *string, tx *transaction.Transaction) error {

	var outpoints []string
	for _, input := range tx.Inputs {
		outpoints = append(outpoints, fmt.Sprintf("%s_%d", input.SourceTXID.String(), input.SourceTxOutIndex))
	}

	if err := asset21repo.CheckBatchInputsExistance(ctx, a.db, assetID, outpoints); err != nil {
		return err
	}

	for _, outpoint := range outpoints {
		if ok, err := redisclient.SetOutpointID(ctx, outpoint, a.redisClient); err != nil {
			return err
		} else if !ok {
			return errors.New("double spent detected")
		} else {
			continue
		}
	}

	return nil
}

func (a *asset21Service) processTransferOutputs(ctx context.Context, assetID *string, inputAddresses []string, outputs []*transaction.TransactionOutput,
	config *asset21model.SystemConfig) (uint64, uint64, uint64, error) {

	var totalOpAmt uint64
	var totalFeeAmt uint64
	var totalTransferAmt uint64

	for _, output := range outputs {
		var scriptTokens []string = strings.Split(output.LockingScript.ToASM(), " ")
		if len(scriptTokens) > 2 {
			if scriptTokens[0] == "OP_FALSE" && scriptTokens[1] == "OP_RETURN" {
				continue
			}
		}

		address, inscription, err := extractTransferDetails(config.Approver, scriptTokens)
		if err != nil {
			return 0, 0, 0, err
		}

		notAllowed, err := a.isBlacklisted(ctx, assetID, &address.AddressString)
		if err != nil {
			return 0, 0, 0, err
		}

		if notAllowed {
			return 0, 0, 0, fmt.Errorf("blacklisted address found in outputs: %s", address.AddressString)
		}

		if err = validateTransferInscription(inscription, config); err != nil {
			return 0, 0, 0, err
		}

		amount, err := strconv.ParseUint(inscription.Amount, 10, 64)
		if err != nil {
			return 0, 0, 0, err
		}

		if address.AddressString == (*config.FeeAddress) {
			totalFeeAmt += amount
		} else if !slices.Contains(inputAddresses, address.AddressString) {
			totalTransferAmt += amount
		}

		totalOpAmt += amount
	}

	return totalOpAmt, totalFeeAmt, totalTransferAmt, nil
}

func (a *asset21Service) extractDeployTxoData(ctx context.Context, outpoint string) (uint64, error) {

	asset21Txo, err := asset21repo.GetTokenTxoData(ctx, a.db, outpoint, asset21model.ASSET21TAG)
	if err != nil {
		return 0, err
	}

	if asset21Txo.Data == nil {
		return 0, errors.New("token inscription data not found for txo")
	}

	currentSupply, err := strconv.ParseUint(asset21Txo.Data.CurrentSupply, 10, 64)
	if err != nil {
		return 0, err
	}

	return currentSupply, nil
}

func (a *asset21Service) processTransferInputs(ctx context.Context, assetID *string, approverPrivKey *primitives.PrivateKey,
	approverPubKey *string, inputs []*transaction.TransactionInput) (uint64, []string, error) {

	var totalIpAmt uint64
	var inputAddresses []string

	for _, input := range inputs {

		var outpoint string = fmt.Sprintf("%s_%d", input.SourceTXID.String(), input.SourceTxOutIndex)
		tokenTxo, err := asset21repo.GetPlainTxo(ctx, nil, &outpoint, a.db)
		if err != nil {
			return 0, nil, err
		}

		if tokenTxo.Script == nil {
			return 0, nil, errors.New("txo locking script not found")
		}

		inputLockingScript, err := script.NewFromHex(*tokenTxo.Script)
		if err != nil {
			return 0, nil, err
		}

		var scriptTokens []string = strings.Split(inputLockingScript.ToASM(), " ")
		address, err := parseTransferAddress(approverPubKey, scriptTokens[5:])
		if err != nil {
			return 0, nil, err
		}

		notAllowed, err := a.isFreezed(ctx, assetID, &address.AddressString)
		if err != nil {
			return 0, nil, err
		}

		if notAllowed {
			return 0, nil, fmt.Errorf("freezed address found in inputs: %s", address.AddressString)
		}

		unlockingScriptTemplate, err := approverUnlock(approverPrivKey, input.UnlockingScript, sighash.ForkID|sighash.All|sighash.AnyOneCanPay)
		if err != nil {
			return 0, nil, err
		}

		input.SetSourceTxOutput(&transaction.TransactionOutput{
			Satoshis:      tokenTxo.Satoshis,
			LockingScript: inputLockingScript,
		})
		input.UnlockingScriptTemplate = unlockingScriptTemplate
		inputAddresses = append(inputAddresses, address.AddressString)

		totalIpAmt += tokenTxo.Data.Asset21.Amt
	}

	return totalIpAmt, inputAddresses, nil
}

func (c *CosignApproverTemplate) Sign(tx *transaction.Transaction, inputIndex uint32) (*script.Script, error) {

	if tx.Inputs[inputIndex].SourceTxOutput() == nil {
		return nil, transaction.ErrEmptyPreviousTx
	}

	sh, err := tx.CalcInputSignatureHash(inputIndex, c.SigHashFlag)
	if err != nil {
		return nil, err
	}

	sig, err := c.PrivateKey.Sign(sh)
	if err != nil {
		return nil, err
	}

	sigBuf := make([]byte, 0)
	sigBuf = append(sigBuf, sig.Serialize()...)
	sigBuf = append(sigBuf, uint8(c.SigHashFlag))

	var a script.Script
	if err = a.AppendPushData(sigBuf); err != nil {
		return nil, err
	}

	chunks, err := c.UserScript.Chunks()
	if err != nil {
		return nil, err
	}

	for _, op := range chunks {
		if err = a.AppendPushData(op.Data); err != nil {
			return nil, err
		}
	}

	return &a, nil
}

func (c *CosignApproverTemplate) EstimateLength(_ *transaction.Transaction, inputIndex uint32) uint32 {
	return 185
}

```

```go
//helper.go which is also used by interals and  service
package asset21service

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"

	primitives "github.com/bsv-blockchain/go-sdk/primitives/ec"
	"github.com/bsv-blockchain/go-sdk/script"
	"github.com/bsv-blockchain/go-sdk/transaction"
	sighash "github.com/bsv-blockchain/go-sdk/transaction/sighash"
	asset21repo "github.com/timechainlabs/neucronserver/internal/database/postgres/asset21"
	"github.com/timechainlabs/neucronserver/internal/models/asset21model"
	"gorm.io/gorm"
)

func lock(a *script.Address, pubkey *primitives.PublicKey) (*script.Script, error) {

	if len(a.PublicKeyHash) != 20 {
		return nil, errors.New("invalid public key hash")
	}

	var s script.Script

	s.AppendOpcodes(script.OpDUP, script.OpHASH160)
	s.AppendPushData(a.PublicKeyHash)
	s.AppendOpcodes(script.OpEQUALVERIFY, script.OpCHECKSIGVERIFY)
	s.AppendPushData(pubkey.Compressed())
	s.AppendOpcodes(script.OpCHECKSIG)

	return &s, nil
}

func createTransferInscription(config *asset21model.SystemConfig, amt uint64) ([]byte, error) {

	var inscription map[string]any = make(map[string]any)
	inscription["p"] = asset21model.ASSET21PROTOCOL
	inscription["op"] = asset21model.TRANSFER
	inscription["sym"] = *config.Symbol
	inscription["dec"] = fmt.Sprintf("%d", config.Decimals)
	inscription["amt"] = fmt.Sprintf("%d", amt)
	inscription["genesis"] = *config.TokenId

	return json.Marshal(&inscription)
}

func createDeployChainInscription(config *asset21model.SystemConfig, operation asset21model.TokenOperation, updatedCurrentSupply uint64,
) ([]byte, error) {

	var inscription map[string]any = make(map[string]any)
	inscription["p"] = asset21model.ASSET21PROTOCOL
	inscription["op"] = operation
	inscription["sym"] = *config.Symbol
	inscription["dec"] = fmt.Sprintf("%d", config.Decimals)
	inscription["genesis"] = *config.TokenId
	inscription["currentSupply"] = fmt.Sprintf("%d", updatedCurrentSupply)

	return json.Marshal(&inscription)
}

func extractTransferDetails(approverPubKey *string, scriptTokens []string) (*script.Address, *asset21model.TransferTokenInscription, error) {

	if len(scriptTokens) != 12 {
		return nil, nil, errors.New("invalid inscription script: insufficient scriptTokens")
	}

	if err := validateAsset21Inscription(scriptTokens); err != nil {
		return nil, nil, err
	}

	inscription, err := parseTransferInscription(scriptTokens[3])
	if err != nil {
		return nil, nil, err
	}

	address, err := parseTransferAddress(approverPubKey, scriptTokens[5:])
	if err != nil {
		return nil, nil, err
	}

	return address, inscription, nil
}

func parseTransferInscription(inscriptionHex string) (*asset21model.TransferTokenInscription, error) {

	decoded, err := hex.DecodeString(inscriptionHex)
	if err != nil {
		return nil, fmt.Errorf("invalid hex in inscription: %w", err)
	}

	var inscription asset21model.TransferTokenInscription
	if err := json.Unmarshal(decoded, &inscription); err != nil {
		return nil, fmt.Errorf("failed to decode inscription JSON: %w", err)
	}

	return &inscription, nil
}

func validateTransferInscription(inscription *asset21model.TransferTokenInscription, config *asset21model.SystemConfig) error {

	if inscription == nil {
		return errors.New("inscription is nil")
	}

	if inscription.Protocol != asset21model.ASSET21PROTOCOL {
		return errors.New("invalid protocol: expected asset-21")
	}

	if inscription.Operation != asset21model.TRANSFER {
		return errors.New("invalid operation: expected transfer")
	}

	if !isPositiveInteger(inscription.Amount) {
		return errors.New("amount must be a positive integer")
	}

	if inscription.TokenID != (*config.TokenId) {
		return errors.New("token ID mismatch")
	}

	if inscription.Symbol != (*config.Symbol) {
		return errors.New("invalid symbol")
	}

	return nil
}

func validateTransferMneeAmount(totalIpAmt uint64, totalOpAmt uint64, totalTransferAmt uint64, totalFeeAmt uint64, isRefund bool, config *asset21model.SystemConfig) error {

	if totalIpAmt != totalOpAmt {
		return errors.New("input amount does not match output amount plus fee")
	}

	if !isRefund {
		if !isFeeValid(totalTransferAmt, totalFeeAmt, config) {
			return errors.New("fee amount is incorrect for the given output range")
		}
	}

	return nil
}

func isFeeValid(transferAmt uint64, feeAmt uint64, config *asset21model.SystemConfig) bool {

	for _, fee := range config.Fees {
		if transferAmt >= fee.MinAmt && transferAmt <= fee.MaxAmt {
			if fee.MaxAmt == feeAmt {
				return true
			} else {
				return false
			}
		}
	}

	return true
}

func validateAsset21Inscription(tokens []string) error {

	if tokens[0] != "OP_FALSE" || tokens[1] != "OP_IF" || tokens[2] != "6173736574" || tokens[4] != "OP_ENDIF" {
		return errors.New("script structure does not match expected inscription format")
	}

	return nil
}

func isPositiveInteger(value string) bool {

	v, ok := new(big.Int).SetString(value, 10)
	return ok && v.Sign() > 0
}

func parseTransferAddress(approverPubKey *string, scriptTokens []string) (owner *script.Address, err error) {

	if err := validateTransferLockingScript(approverPubKey, scriptTokens); err != nil {
		return nil, err
	}

	hash, err := hex.DecodeString(scriptTokens[2])
	if err != nil {
		return nil, err
	}

	address, err := script.NewAddressFromPublicKeyHash(hash, true)
	if err != nil {
		return nil, err
	}

	return address, nil
}

func validateTransferLockingScript(approverPubKey *string, tokens []string) error {

	if len(tokens) != 7 {
		return errors.New("locking script must contain exactly 7 tokens")
	}

	if !(tokens[0] == "OP_DUP" &&
		tokens[1] == "OP_HASH160" &&
		tokens[3] == "OP_EQUALVERIFY" &&
		tokens[4] == "OP_CHECKSIGVERIFY" &&
		tokens[6] == "OP_CHECKSIG") {
		return fmt.Errorf("invalid transfer locking script")
	}

	if tokens[5] != *approverPubKey {
		return fmt.Errorf("invalid approver public key: expected %s, got %s", *approverPubKey, tokens[5])
	}

	return nil
}

func approverUnlock(key *primitives.PrivateKey, userScript *script.Script, sigHashFlag sighash.Flag) (*CosignApproverTemplate, error) {

	if key == nil {
		return nil, errors.New("private key not supplied")
	}

	return &CosignApproverTemplate{
		SigHashFlag: sigHashFlag,
		PrivateKey:  key,
		UserScript:  userScript,
	}, nil
}

func fetchOwnersFromScript(scriptTokens []string) (*script.Address, *string, error) {

	if len(scriptTokens) >= 5 {
		if isTransferScript(scriptTokens[5:]) {
			trasnferScript, err := script.NewFromASM(strings.Join(scriptTokens[5:], " "))
			if err != nil {
				return nil, nil, err
			}

			parts, err := trasnferScript.Chunks()
			if err != nil {
				return nil, nil, err
			}

			address, err := script.NewAddressFromPublicKeyHash(parts[2].Data, true)
			if err != nil {
				return nil, nil, err
			}

			return address, &scriptTokens[10], nil
		}

		bsvScript, err := script.NewFromASM(strings.Join(scriptTokens[5:], " "))
		if err != nil {
			return nil, nil, err
		}

		if bsvScript.IsP2PKH() {
			parts, err := bsvScript.Chunks()
			if err != nil {
				return nil, nil, err
			}

			address, err := script.NewAddressFromPublicKeyHash(parts[2].Data, true)
			if err != nil {
				return nil, nil, err
			}

			return address, nil, nil
		}
	}

	return nil, nil, errors.New("trailing script is not a valid P2PKH script")
}

func isTransferScript(tokens []string) bool {

	if len(tokens) != 7 {
		return false
	}

	if !(tokens[0] == "OP_DUP" &&
		tokens[1] == "OP_HASH160" &&
		tokens[3] == "OP_EQUALVERIFY" &&
		tokens[4] == "OP_CHECKSIGVERIFY" &&
		tokens[6] == "OP_CHECKSIG") {
		return false
	}

	return true
}

func extractInscriptionFromScript(scriptTokens []string) (map[string]any, error) {

	decoded, err := hex.DecodeString(scriptTokens[3])
	if err != nil {
		return nil, err
	}

	var inscription map[string]any
	if err = json.Unmarshal(decoded, &inscription); err != nil {
		return nil, err
	}

	return inscription, nil
}

func recordTxInDB(tx *transaction.Transaction, db *gorm.DB, assetID *string) error {

	var retryCount uint8 = 0
	var dbTx *gorm.DB = db.Begin()
	var txID string = tx.TxID().String()
	var err error

retry:

	if retryCount == 50 {
		err = dbTx.Rollback().Error
		if err != nil {
			log.Default().Printf("Error: %s\n", err.Error())
			return err
		}

		return errors.New("record in db failed")
	}

	if err != nil {
		err = dbTx.Rollback().Error
		if err != nil {
			log.Default().Printf("Error: %s\n", err.Error())
		}

		time.Sleep(time.Second)

		dbTx = db.Begin()
	}

	var inputOutpoints []string

	for _, input := range tx.Inputs {
		inputOutpoints = append(inputOutpoints, fmt.Sprintf("%s_%d", input.SourceTXID.String(), input.SourceTxOutIndex))
	}

	if err = asset21repo.MarkTxosSpent(dbTx, inputOutpoints, &txID); err != nil {
		log.Default().Printf("Error: %s\n", err.Error())
		retryCount++
		goto retry
	}

	for idx, output := range tx.Outputs {
		var scriptTokens []string = strings.Split(output.LockingScript.ToASM(), " ")
		if len(scriptTokens) > 2 {
			if scriptTokens[0] == "OP_FALSE" && scriptTokens[1] == "OP_RETURN" {
				continue
			}
		}

		var outpoint string = fmt.Sprintf("%s_%d", txID, idx)

		address, cosigner, err := fetchOwnersFromScript(scriptTokens)
		if err != nil {
			log.Default().Printf("Error: %s\n", err.Error())
			retryCount++
			goto retry
		}

		inscription, err := extractInscriptionFromScript(scriptTokens)
		if err != nil {
			log.Default().Printf("Error: %s\n", err.Error())
			retryCount++
			goto retry
		}

		if err = asset21repo.CreateNewTxos(dbTx, assetID, &outpoint, &txID, uint32(idx), address.AddressString, output.LockingScriptHex()); err != nil {
			log.Default().Printf("Error: %s\n", err.Error())
			retryCount++
			goto retry
		}

		if err = asset21repo.CreateAsset21TxoDataEntry(dbTx, &outpoint, &txID, uint32(idx), inscription); err != nil {
			log.Default().Printf("Error: %s\n", err.Error())
			retryCount++
			goto retry
		}

		if cosigner != nil {
			scriptOwner := map[string]any{"address": address.AddressString, "cosigner": cosigner}
			if err = asset21repo.CreateDeployOrCosignTxoDataEntry(dbTx, &outpoint, &txID, uint32(idx), asset21model.COSIGNTAG, scriptOwner); err != nil {
				log.Default().Printf("Error: %s\n", err.Error())
				retryCount++
				goto retry
			}
		} else {
			scriptOwner := map[string]any{"address": address.AddressString}
			if err = asset21repo.CreateDeployOrCosignTxoDataEntry(dbTx, &outpoint, &txID, uint32(idx), asset21model.DEPLOYTAG, scriptOwner); err != nil {
				log.Default().Printf("Error: %s\n", err.Error())
				retryCount++
				goto retry
			}
		}
	}

	err = dbTx.Commit().Error
	if err != nil {
		log.Default().Printf("Error: %s\n", err.Error())
		retryCount++
		goto retry
	}

	return nil
}

func inscribeAsset21(tx *transaction.Transaction, lockingScript *script.Script, inscription []byte) error {

	assetyzerScript, err := script.NewFromASM(
			fmt.Sprintf("OP_FALSE OP_IF 6173736574 %s OP_ENDIF %s", hex.EncodeToString(inscription), lockingScript.ToASM()),
	)
	if err != nil {
		return err
	}

	tx.AddOutput(&transaction.TransactionOutput{
		Satoshis:      1,
		LockingScript: assetyzerScript,
	})

	return nil
}

```
