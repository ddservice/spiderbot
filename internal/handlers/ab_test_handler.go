package handlers

import (
	"encoding/json"
	"hash/fnv"
	"spider-bot/internal/database"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// ABTestHandler handles A/B test campaign endpoints
type ABTestHandler struct {
	abTestService *services.ABTestService
}

func NewABTestHandler(abTestService *services.ABTestService) *ABTestHandler {
	return &ABTestHandler{abTestService: abTestService}
}

// CreateABTest handles POST /api/phishing/ab-test/create
func (h *ABTestHandler) CreateABTest(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Authentication required",
		})
	}

	var req struct {
		TargetID    string   `json:"target_id"`
		TemplateIDs []string `json:"template_ids"`
		Name        string   `json:"name"`
		Message     string   `json:"message"`
	}

	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	if req.TargetID == "" || req.Name == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "target_id and name are required",
		})
	}

	if len(req.TemplateIDs) < 2 {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "A/B test requires at least 2 templates",
		})
	}

	// Validate templates exist
	for _, templateID := range req.TemplateIDs {
		if _, err := uuid.Parse(templateID); err != nil {
			// Try slug lookup
			var slugStr string
			err := database.DB.QueryRow("SELECT slug FROM templates WHERE id = ?", templateID).Scan(&slugStr)
			if err != nil {
				return c.JSON(fiber.Map{
					"success": false,
					"error":   "Template not found: " + templateID,
				})
			}
		}
	}

	campaigns, err := h.abTestService.CreateABTestCampaign(req.TargetID, req.Name, req.Message, userID, req.TemplateIDs)
	if err != nil {
		log.Error().Err(err).Strs("templates", req.TemplateIDs).Msg("Failed to create A/B test")
		return c.JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	abTestID := ""
	if len(campaigns) > 0 && campaigns[0].ABTestID != nil {
		abTestID = campaigns[0].ABTestID.String()
	}
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"campaigns":  campaigns,
			"groups":     []string{"group_a", "group_b"},
			"message":    "A/B test created successfully",
			"ab_test_id": abTestID,
			"share_url":  "/ab/" + abTestID,
		},
	})
}

// ListABTests returns one summary per A/B test, grouped by ab_test_id.
func (h *ABTestHandler) ListABTests(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{"success": false, "error": "Authentication required"})
	}
	results, err := h.abTestService.ListABTests(userID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": results})
}

// GetABTestResult returns the comparison for one ab_test_id.
func (h *ABTestHandler) GetABTestResult(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{"success": false, "error": "Authentication required"})
	}
	result, err := h.abTestService.CompareABResults(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": result})
}

func (h *ABTestHandler) StopABTestByID(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{"success": false, "error": "Authentication required"})
	}
	if err := h.abTestService.StopABTestByID(c.Params("id")); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "A/B test stopped"})
}

// RedirectABTest is the public split link. Visitors are assigned to A or B by a
// stable hash of their IP + test id, so one handset sees one group repeatedly.
func (h *ABTestHandler) RedirectABTest(c fiber.Ctx) error {
	id := c.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return c.Status(fiber.StatusNotFound).SendString("A/B test not found")
	}
	var linkA, linkB string
	if err := database.DB.QueryRow(
		`SELECT COALESCE(MAX(CASE WHEN a_b_test_group = 'group_a' AND status = 'active' THEN short_link END), ''),
		        COALESCE(MAX(CASE WHEN a_b_test_group = 'group_b' AND status = 'active' THEN short_link END), '')
		   FROM campaigns WHERE CAST(ab_test_id AS TEXT) = ?`,
		id,
	).Scan(&linkA, &linkB); err != nil {
		return c.Status(fiber.StatusNotFound).SendString("A/B test not found")
	}
	if linkA == "" && linkB == "" {
		return c.Status(fiber.StatusNotFound).SendString("A/B test has no active campaign")
	}
	chosen := linkA
	if linkA == "" {
		chosen = linkB
	} else if linkB != "" {
		hash := fnv.New32a()
		_, _ = hash.Write([]byte(middleware.ClientIP(c)))
		_, _ = hash.Write([]byte(id))
		if hash.Sum32()%2 == 1 {
			chosen = linkB
		}
	}
	return c.Redirect().Status(fiber.StatusFound).To(chosen)
}

// CompareABTest handles GET /api/ab-test/compare/:abTestID
func (h *ABTestHandler) CompareABTest(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Authentication required",
		})
	}

	abTestID := c.Params("abTestID")
	if _, err := uuid.Parse(abTestID); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Invalid A/B test ID",
		})
	}

	result, err := h.abTestService.CompareABResults(abTestID)
	if err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    result,
	})
}

// ListABTestCampaigns handles GET /api/ab-test/campaigns
func (h *ABTestHandler) ListABTestCampaigns(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Authentication required",
		})
	}

	campaigns, err := h.abTestService.GetABTestCampaigns(userID)
	if err != nil {
		log.Error().Err(err).Str("user_id", userID).Msg("Failed to list A/B test campaigns")
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Failed to list A/B test campaigns",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    campaigns,
	})
}

// GetABTestComparison handles GET /api/ab-test/comparison/:campaignID
func (h *ABTestHandler) GetABTestComparison(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Authentication required",
		})
	}

	campaignID := c.Params("campaignID")
	comparison, err := h.abTestService.GetABTestComparison(campaignID)
	if err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    comparison,
	})
}

// StopABTest handles POST /api/ab-test/stop/:campaignID
func (h *ABTestHandler) StopABTest(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Authentication required",
		})
	}

	campaignID := c.Params("campaignID")
	err := h.abTestService.StopABTest(campaignID)
	if err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "A/B test stopped",
	})
}

// CaptureABTestData handles data capture for A/B test campaigns
func (h *ABTestHandler) CaptureABTestData(c fiber.Ctx) error {
	var body map[string]interface{}
	if err := json.Unmarshal(c.Request().Body(), &body); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	campaignCode := ""
	if cc, ok := body["campaign_id"].(string); ok {
		campaignCode = cc
	}

	campaignID := ""
	if campaignCode != "" {
		var campaignIDStr string
		err := database.DB.QueryRow(
			"SELECT id FROM campaigns WHERE short_link = ?",
			"/s/"+campaignCode).Scan(&campaignIDStr)
		if err != nil {
			campaignID = campaignCode
		} else {
			campaignID = campaignIDStr
		}
	}

	if campaignID == "" {
		return c.JSON(fiber.Map{"success": false, "error": "No campaign_id"})
	}

	ipAddr := middleware.ClientIP(c)
	userAgent := c.Get("User-Agent")
	data := services.GetDeviceData(ipAddr, userAgent)

	// Merge body data with device data
	for k, v := range body {
		data[k] = v
	}

	err := h.abTestService.RecordABTestData(campaignID, ipAddr, data)
	if err != nil {
		log.Error().Err(err).Str("campaign_id", campaignID).Msg("Failed to record A/B test data")
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "A/B test data captured",
	})
}
