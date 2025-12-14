package ports

import (
	"github.com/gofiber/fiber/v2"

	"github.com/bsv-blockchain/go-overlay-services/pkg/core/asset21"
	"github.com/bsv-blockchain/go-overlay-services/pkg/core/engine"
	"github.com/bsv-blockchain/go-overlay-services/pkg/server/internal/app"
	"github.com/bsv-blockchain/go-overlay-services/pkg/server/internal/ports/decorators"
	"github.com/bsv-blockchain/go-overlay-services/pkg/server/internal/ports/openapi"
)

// HandlerRegistryService defines the main point for registering HTTP handler dependencies.
// It acts as a central registry for mapping API endpoints to their handler implementations.
type HandlerRegistryService struct {
	lookupDocumentation       *LookupProviderDocumentationHandler
	startGASPSync             *StartGASPSyncHandler
	topicManagerDocumentation *TopicManagerDocumentationHandler
	submitTransaction         *SubmitTransactionHandler
	syncAdvertisements        *SyncAdvertisementsHandler
	requestForeignGASPNode    *RequestForeignGASPNodeHandler
	requestSyncResponse       *RequestSyncResponseHandler
	metadataHandler           *MetadataHandler
	lookupQuestion            *LookupQuestionHandler
	arcIngest                 decorators.Handler
	asset21Handler            *Asset21Handler
}

// ArcIngest implements openapi.ServerInterface.
func (h *HandlerRegistryService) ArcIngest(c *fiber.Ctx) error {
	return h.arcIngest.Handle(c)
}

// LookupQuestion implements openapi.ServerInterface.
func (h *HandlerRegistryService) LookupQuestion(c *fiber.Ctx) error {
	return h.lookupQuestion.Handle(c)
}

// ListLookupServiceProviders method delegates the request to the configured lookup list handler.
func (h *HandlerRegistryService) ListLookupServiceProviders(c *fiber.Ctx) error {
	return h.metadataHandler.Handle(c, app.LookupsMetadataServiceMetadataType)
}

// AdvertisementsSync method delegates the request to the configured sync advertisements handler.
func (h *HandlerRegistryService) AdvertisementsSync(c *fiber.Ctx) error {
	return h.syncAdvertisements.Handle(c)
}

// GetLookupServiceProviderDocumentation method delegates the request to the configured lookup service provider documentation handler.
func (h *HandlerRegistryService) GetLookupServiceProviderDocumentation(c *fiber.Ctx, params openapi.GetLookupServiceProviderDocumentationParams) error {
	return h.lookupDocumentation.Handle(c, params)
}

// GetTopicManagerDocumentation method delegates the request to the configured topic manager documentation handler.
func (h *HandlerRegistryService) GetTopicManagerDocumentation(c *fiber.Ctx, params openapi.GetTopicManagerDocumentationParams) error {
	return h.topicManagerDocumentation.Handle(c, params)
}

// SubmitTransaction method delegates the request to the configured submit transaction handler.
func (h *HandlerRegistryService) SubmitTransaction(c *fiber.Ctx, params openapi.SubmitTransactionParams) error {
	return h.submitTransaction.Handle(c, params)
}

// ListTopicManagers method delegates the request to the configured topic managers list handler.
func (h *HandlerRegistryService) ListTopicManagers(c *fiber.Ctx) error {
	return h.metadataHandler.Handle(c, app.TopicManagersServiceMetadataType)
}

// StartGASPSync method delegates the request to the configured start GASP sync handler.
func (h *HandlerRegistryService) StartGASPSync(c *fiber.Ctx) error {
	return h.startGASPSync.Handle(c)
}

// RequestForeignGASPNode method delegates the request to the configured request foreign GASP node handler.
func (h *HandlerRegistryService) RequestForeignGASPNode(c *fiber.Ctx, params openapi.RequestForeignGASPNodeParams) error {
	return h.requestForeignGASPNode.Handle(c, params)
}

// RequestSyncResponse method delegates the request to the configured request sync response handler.
func (h *HandlerRegistryService) RequestSyncResponse(c *fiber.Ctx, params openapi.RequestSyncResponseParams) error {
	return h.requestSyncResponse.Handle(c, params)
}

// IssueAsset21Token method delegates to the asset21 handler.
func (h *HandlerRegistryService) IssueAsset21Token(c *fiber.Ctx) error {
	if h.asset21Handler == nil {
		return c.Status(500).JSON(fiber.Map{"error": "Asset21 not configured"})
	}
	return h.asset21Handler.IssueToken(c)
}

// MintAsset21Token method delegates to the asset21 handler.
func (h *HandlerRegistryService) MintAsset21Token(c *fiber.Ctx) error {
	if h.asset21Handler == nil {
		return c.Status(500).JSON(fiber.Map{"error": "Asset21 not configured"})
	}
	return h.asset21Handler.MintToken(c)
}

// BurnAsset21Token method delegates to the asset21 handler.
func (h *HandlerRegistryService) BurnAsset21Token(c *fiber.Ctx) error {
	if h.asset21Handler == nil {
		return c.Status(500).JSON(fiber.Map{"error": "Asset21 not configured"})
	}
	return h.asset21Handler.BurnToken(c)
}

// GetAsset21TokenInfo method delegates to the asset21 handler.
func (h *HandlerRegistryService) GetAsset21TokenInfo(c *fiber.Ctx, assetId string) error {
	if h.asset21Handler == nil {
		return c.Status(500).JSON(fiber.Map{"error": "Asset21 not configured"})
	}
	return h.asset21Handler.GetTokenInfo(c, assetId)
}

// NewHandlerRegistryService creates and returns a new HandlerRegistryService instance.
// It initializes all handler implementations with their required dependencies.
func NewHandlerRegistryService(provider engine.OverlayEngineProvider, cfg *decorators.ARCAuthorizationDecoratorConfig, asset21Storage interface{}, approverPubKeyHex string) *HandlerRegistryService {
	var asset21Service *asset21.Service
	if asset21Storage != nil {
		if storage, ok := asset21Storage.(*asset21.Asset21Storage); ok {
			if eng, ok := provider.(*engine.Engine); ok {
				asset21Service = asset21.NewService(eng, storage, approverPubKeyHex)
			}
		}
	}
	return &HandlerRegistryService{
		lookupDocumentation: NewLookupProviderDocumentationHandler(provider),
		startGASPSync:       NewStartGASPSyncHandler(provider),
		arcIngest:           decorators.NewArcAuthorizationDecorator(NewARCIngestHandler(provider), cfg),
		metadataHandler: NewMetadataHandler(
			app.NewMetadataService(
				app.NewLookupListService(provider),
				app.NewTopicManagersMetadataService(provider),
			)),
		lookupQuestion:            NewLookupQuestionHandler(provider),
		topicManagerDocumentation: NewTopicManagerDocumentationHandler(provider),
		submitTransaction:         NewSubmitTransactionHandler(provider),
		syncAdvertisements:        NewSyncAdvertisementsHandler(provider),
		requestForeignGASPNode:    NewRequestForeignGASPNodeHandler(provider),
		requestSyncResponse:       NewRequestSyncResponseHandler(provider),
		asset21Handler:            NewAsset21Handler(asset21Service),
	}
}
