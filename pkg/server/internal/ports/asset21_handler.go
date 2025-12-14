package ports

import (
	"github.com/gofiber/fiber/v2"

	"github.com/bsv-blockchain/go-overlay-services/pkg/core/asset21"
)

// Asset21Handler handles asset21 endpoints
type Asset21Handler struct {
	service *asset21.Service
}

// NewAsset21Handler creates a new asset21 handler
func NewAsset21Handler(service *asset21.Service) *Asset21Handler {
	return &Asset21Handler{service: service}
}

// IssueToken handles POST /api/v1/asset21/issue
func (h *Asset21Handler) IssueToken(c *fiber.Ctx) error {
	var req struct {
		BeefHex       string `json:"beefHex"`
		AssetId       string `json:"assetId"`
		Symbol        string `json:"symbol"`
		IssuerAddress string `json:"issuerAddress"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	assetID, err := h.service.IssueToken(c.Context(), req.BeefHex, req.AssetId, req.Symbol, req.IssuerAddress)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"assetId": *assetID})
}

// MintToken handles POST /api/v1/asset21/mint
func (h *Asset21Handler) MintToken(c *fiber.Ctx) error {
	var req struct {
		BeefHex string `json:"beefHex"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	txid, err := h.service.MintToken(c.Context(), req.BeefHex)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"txid": *txid})
}

// BurnToken handles POST /api/v1/asset21/burn
func (h *Asset21Handler) BurnToken(c *fiber.Ctx) error {
	var req struct {
		BeefHex string `json:"beefHex"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	txid, err := h.service.BurnToken(c.Context(), req.BeefHex)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"txid": *txid})
}

// GetTokenInfo handles GET /api/v1/asset21/token/{assetId}
func (h *Asset21Handler) GetTokenInfo(c *fiber.Ctx, assetId string) error {
	record, err := h.service.GetTokenInfo(c.Context(), assetId)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Token not found"})
	}

	return c.JSON(record)
}
