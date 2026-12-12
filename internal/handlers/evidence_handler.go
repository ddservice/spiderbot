package handlers

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"spider-bot/internal/database"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
)

// Evidence export and verification.
//
// A chat message is a notification, not a record: it can be edited and there is no way
// to show later that the numbers are the ones the server wrote. This exposes the same
// facts as a signed bundle that someone else can check, plus a verification endpoint so
// the checking does not require this server to be trusted.
type EvidenceHandler struct {
	secret []byte
}

func NewEvidenceHandler(secret []byte) *EvidenceHandler {
	return &EvidenceHandler{secret: secret}
}

// Export builds the bundle for one record.
func (h *EvidenceHandler) Export(c fiber.Ctx) error {
	id := c.Params("id")
	if strings.TrimSpace(id) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "missing id"})
	}

	var (
		campaign, ip, ua, deviceJSON, locJSON, gpsJSON, formData, address, createdAt string
		port                                                                         int
	)
	err := database.DB.QueryRow(
		`SELECT COALESCE(c.name, ''), COALESCE(CAST(d.ip_address AS TEXT), ''),
		        COALESCE(d.user_agent, ''), COALESCE(CAST(d.device_info AS TEXT), '{}'),
		        COALESCE(CAST(d.location AS TEXT), '{}'), COALESCE(CAST(d.gps_data AS TEXT), '{}'),
		        COALESCE(d.form_data, ''), COALESCE(d.osint_address, ''),
		        CAST(d.created_at AS TEXT), COALESCE(d.client_port, 0)
		   FROM data_records d
		   LEFT JOIN campaigns c ON c.id = d.campaign_id
		  WHERE d.id = ?`, id,
	).Scan(&campaign, &ip, &ua, &deviceJSON, &locJSON, &gpsJSON, &formData, &address, &createdAt, &port)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "error": "record not found"})
	}

	var device, loc, gps map[string]interface{}
	_ = json.Unmarshal([]byte(deviceJSON), &device)
	_ = json.Unmarshal([]byte(locJSON), &loc)
	_ = json.Unmarshal([]byte(gpsJSON), &gps)

	bundle, err := services.NewEvidence(services.EvidenceInputs{
		RecordID:   id,
		Campaign:   campaign,
		IP:         cleanIP(ip),
		ClientPort: port,
		UserAgent:  ua,
		CreatedAt:  parseStoredTime(createdAt),
		Device:     device,
		GPS:        gps,
		Location:   loc,
		Address:    address,
		FormData:   formData,
		Issuer:     c.Query("issuer"),
	}, h.secret)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false, "error": "cannot build the bundle: " + err.Error(),
		})
	}

	// Downloading is the default because the point is to hand this to someone else.
	if c.Query("download") == "1" {
		filename := fmt.Sprintf("evidence-%s.json", id)
		c.Set("Content-Disposition", `attachment; filename="`+filename+`"`)
		c.Set("Content-Type", "application/json; charset=utf-8")
		out, _ := json.MarshalIndent(bundle, "", "  ")
		return c.Send(out)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"bundle":  bundle,
			"summary": bundle.HumanSummary(),
		},
	})
}

// VerifyRequest is what a holder posts to check a bundle.
type VerifyRequest struct {
	Bundle json.RawMessage `json:"bundle"`
}

// Verify checks a bundle and explains any failure.
func (h *EvidenceHandler) Verify(c fiber.Ctx) error {
	var req VerifyRequest
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil || len(req.Bundle) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false, "error": "expected {\"bundle\": {...}}",
		})
	}

	var bundle services.EvidenceBundle
	if err := json.Unmarshal(req.Bundle, &bundle); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false, "error": "bundle is not valid JSON: " + err.Error(),
		})
	}

	if err := services.Verify(bundle, h.secret); err != nil {
		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"valid":  false,
				"reason": err.Error(),
			},
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"valid":           true,
			"record_id":       bundle.RecordID,
			"captured_at_utc": bundle.CapturedAtUTC,
			"captured_at_ict": bundle.CapturedAtICT,
			"payload_sha256":  bundle.PayloadHash,
			"verified_at":     time.Now().UTC().Format(time.RFC3339),
		},
	})
}

// CheckSecret verifies a candidate captured value against a bundle's form hash.
//
// This is the one thing a holder of the bundle cannot do alone: they have the hash but
// not the canonical serialisation it was taken over. Posting a candidate here says
// "does this match" without this server revealing the stored value.
func (h *EvidenceHandler) CheckSecret(c fiber.Ctx) error {
	var req struct {
		Bundle json.RawMessage `json:"bundle"`
		Value  string          `json:"value"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil || len(req.Bundle) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false, "error": "expected {\"bundle\": {...}, \"value\": \"...\"}",
		})
	}

	var bundle services.EvidenceBundle
	if err := json.Unmarshal(req.Bundle, &bundle); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "bad bundle"})
	}
	if err := services.Verify(bundle, h.secret); err != nil {
		return c.JSON(fiber.Map{
			"success": true,
			"data":    fiber.Map{"valid": false, "reason": "bundle did not verify: " + err.Error()},
		})
	}
	if bundle.FormHash == "" {
		return c.JSON(fiber.Map{
			"success": true,
			"data":    fiber.Map{"valid": false, "reason": "this bundle carries no form hash"},
		})
	}

	// The comparison is done against the canonical form of the candidate, produced the
	// same way the original was, so formatting cannot cause a false negative.
	candidate := map[string]interface{}{}
	for _, name := range bundle.FormFieldList {
		candidate[name] = req.Value
	}

	var matched bool
	if canonical, err := services.CanonicalJSON(map[string]interface{}{"fields": candidate}); err == nil {
		matched = services.HashSecret(canonical) == bundle.FormHash
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"valid":   true,
			"matched": matched,
			"note":    "matched reports whether the submitted value reproduces the bundle's form hash",
		},
	})
}
