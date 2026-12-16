package services

import (
	"fmt"
	"spider-bot/internal/database"
	"spider-bot/internal/utils"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// ABTestService handles A/B testing for campaigns
type ABTestService struct{}

func NewABTestService() *ABTestService {
	return &ABTestService{}
}

// ABTestCampaignRequest represents the request to create an A/B test
type ABTestCampaignRequest struct {
	TargetID     string   `json:"target_id"`
	TemplateIDs  []string `json:"template_ids"` // UUIDs of templates to compare
	Name         string   `json:"name"`
	Message      string   `json:"message"`
	Link         string   `json:"link"`
	MaxClicks    int      `json:"max_clicks"`
	GroupAClicks int      `json:"-"` // internal
	GroupBClicks int      `json:"-"` // internal
}

// ABTestResult represents the comparison result between group A and B
type ABTestResult struct {
	ABTestID    string            `json:"ab_test_id"`
	Name        string            `json:"name"`
	TotalClicks int               `json:"total_clicks"`
	GroupA      ABTestGroupResult `json:"group_a"`
	GroupB      ABTestGroupResult `json:"group_b"`
	Winner      string            `json:"winner"` // "group_a", "group_b", or "tie"
	Status      string            `json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
}

// ABTestGroupResult represents results for one group
type ABTestGroupResult struct {
	GroupID      string  `json:"group_id"`
	TemplateID   string  `json:"template_id"`
	TemplateName string  `json:"template_name"`
	CampaignID   string  `json:"campaign_id"`
	ShortLink    string  `json:"short_link"`
	Status       string  `json:"status"`
	Clicks       int     `json:"clicks"`
	DataRecords  int     `json:"data_records"`
	Conversion   float64 `json:"conversion"`
}

// CreateABTestCampaign creates two campaigns (group A and group B) for A/B testing
func (s *ABTestService) CreateABTestCampaign(targetID, name, message, userID string, templateIDs []string) ([]database.Campaign, error) {
	if len(templateIDs) < 2 {
		return nil, fmt.Errorf("A/B test requires at least 2 templates")
	}

	if len(templateIDs) > 2 {
		// Only use first 2 templates
		templateIDs = templateIDs[:2]
	}

	abTestUUID := uuid.New()
	userUUID := uuid.MustParse(userID)
	targetUUID := uuid.MustParse(targetID)
	abTestUUIDStr := abTestUUID.String()

	var campaigns []database.Campaign

	groups := []string{"group_a", "group_b"}

	for i, templateID := range templateIDs {
		group := groups[i]
		campaignUUID := uuid.New()
		shortCode := GenerateShortCode()
		shortLink := fmt.Sprintf("/s/%s", shortCode)
		link := fmt.Sprintf("%s?ab_test=%s&group=%s", GenerateShortCode(), abTestUUIDStr, group)

		templateUUID, err := uuid.Parse(templateID)
		if err != nil {
			// Try slug lookup
			var slugStr string
			slugErr := database.DB.QueryRow("SELECT slug FROM templates WHERE id = ?", templateID).Scan(&slugStr)
			if slugErr == nil && slugStr != "" {
				var idStr string
				database.DB.QueryRow("SELECT id FROM templates WHERE slug = ? AND status = 'active'", slugStr).Scan(&idStr)
				templateUUID, _ = uuid.Parse(idStr)
			}
		}

		campaign := &database.Campaign{
			ID:          campaignUUID,
			TargetID:    targetUUID,
			TemplateID:  templateUUID,
			Name:        fmt.Sprintf("%s [%s]", name, group),
			Message:     &message,
			Link:        link,
			ShortLink:   shortLink,
			Status:      "active",
			Permission:  "gps",
			MaxClicks:   0,
			ClickCount:  0,
			UserID:      userUUID,
			ABTestID:    &abTestUUID,
			ABTestGroup: &group,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		_, err = database.DB.Exec(
			`INSERT INTO campaigns (id, target_id, template_id, name, message, link, short_link, user_id,
			 status, permissions, max_clicks, click_count, ab_test_id, a_b_test_group, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'active', 'gps', 0, 0, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
			campaignUUID.String(), targetUUID.String(), templateUUID.String(),
			name+" ["+group+"]", message,
			shortCode+"?ab_test="+abTestUUIDStr+"&group="+group, shortLink,
			userUUID.String(), abTestUUIDStr, group)
		if err != nil {
			log.Error().Err(err).Str("group", group).Msg("Failed to create A/B test campaign")
			return nil, err
		}

		campaigns = append(campaigns, *campaign)
	}

	log.Info().
		Str("ab_test_id", abTestUUIDStr).
		Strs("groups", groups).
		Str("target", targetID).
		Msg("A/B test campaigns created")

	return campaigns, nil
}

// CompareABResults compares results between group A and group B
func (s *ABTestService) CompareABResults(abTestID string) (*ABTestResult, error) {
	if _, err := uuid.Parse(abTestID); err != nil {
		return nil, fmt.Errorf("invalid A/B test ID")
	}

	type groupRow struct {
		result       ABTestGroupResult
		campaignName string
		createdAt    string
	}

	load := func(group string) (*groupRow, error) {
		var row groupRow
		var clicks, dataRecords int
		err := database.DB.QueryRow(
			`SELECT CAST(c.id AS TEXT), CAST(c.template_id AS TEXT), COALESCE(t.name, ''),
			        COALESCE(c.short_link, ''), c.name, c.status, c.click_count,
			        (SELECT COUNT(*) FROM data_records d WHERE CAST(d.campaign_id AS TEXT) = CAST(c.id AS TEXT)),
			        COALESCE(CAST(c.created_at AS TEXT), '')
			   FROM campaigns c LEFT JOIN templates t ON t.id = c.template_id
			  WHERE CAST(c.ab_test_id AS TEXT) = ? AND c.a_b_test_group = ?
			  ORDER BY c.created_at ASC LIMIT 1`,
			abTestID, group,
		).Scan(&row.result.CampaignID, &row.result.TemplateID, &row.result.TemplateName,
			&row.result.ShortLink, &row.campaignName, &row.result.Status,
			&clicks, &dataRecords, &row.createdAt)
		if err != nil {
			return nil, err
		}
		row.result.GroupID = group
		row.result.Clicks = clicks
		row.result.DataRecords = dataRecords
		row.result.Conversion = calculateConversionRate(clicks, dataRecords)
		return &row, nil
	}

	a, err := load("group_a")
	if err != nil {
		return nil, fmt.Errorf("A/B test not found")
	}
	b, err := load("group_b")
	if err != nil {
		return nil, fmt.Errorf("A/B test not found")
	}

	result := &ABTestResult{
		ABTestID:    abTestID,
		Name:        strings.TrimSuffix(a.campaignName, " [group_a]"),
		GroupA:      a.result,
		GroupB:      b.result,
		TotalClicks: a.result.Clicks + b.result.Clicks,
		CreatedAt:   parseABTestTime(a.createdAt),
		Status:      "running",
	}
	if a.result.Status != "active" && b.result.Status != "active" {
		result.Status = "stopped"
	}

	// Conversion rate is the primary winner; clicks break a conversion tie.
	if result.TotalClicks > 0 {
		switch {
		case a.result.Clicks > 0 && b.result.Clicks == 0:
			result.Winner = "group_a"
		case b.result.Clicks > 0 && a.result.Clicks == 0:
			result.Winner = "group_b"
		case a.result.Conversion > b.result.Conversion:
			result.Winner = "group_a"
		case b.result.Conversion > a.result.Conversion:
			result.Winner = "group_b"
		case a.result.Clicks > b.result.Clicks:
			result.Winner = "group_a"
		case b.result.Clicks > a.result.Clicks:
			result.Winner = "group_b"
		default:
			result.Winner = "tie"
		}
	}

	return result, nil
}

func parseABTestTime(value string) time.Time {
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999-07",
		"2006-01-02 15:04:05-07",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
	} {
		if t, err := time.Parse(layout, value); err == nil {
			return t
		}
	}
	return time.Time{}
}

// GetABTestCampaigns returns all A/B test campaigns for a user
func (s *ABTestService) GetABTestCampaigns(userID string) ([]database.Campaign, error) {
	rows, err := database.DB.Query(
		"SELECT id, target_id, template_id, name, COALESCE(message,'') || '', link, short_link, "+
			"status, COALESCE(CAST(scheduled_at AS TEXT), '') || '', COALESCE(CAST(expires_at AS TEXT), '') || '', "+
			"COALESCE(max_clicks,0) || '', COALESCE(click_count,0) || '', permissions, "+
			"user_id, COALESCE(a_b_test_group,'') || '', created_at, updated_at "+
			"FROM campaigns WHERE user_id = ? AND a_b_test_group IS NOT NULL AND a_b_test_group != '' "+
			"ORDER BY created_at DESC", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	campaigns := make([]database.Campaign, 0)
	for rows.Next() {
		var idStr, targetIDStr, templateIDStr, name, link, shortLink, status, userIdStr, permission, abGroup string
		var msgStr *string
		var maxClicksStr, clickCountStr string
		var createdAtStr, updatedAtStr string

		if err := rows.Scan(
			&idStr, &targetIDStr, &templateIDStr, &name, &msgStr, &link, &shortLink,
			&status, &createdAtStr, &updatedAtStr, &maxClicksStr, &clickCountStr,
			&permission, &userIdStr, &abGroup, &createdAtStr, &updatedAtStr,
		); err != nil {
			continue
		}

		var c database.Campaign
		if uid, e := uuid.Parse(idStr); e == nil {
			c.ID = uid
		}
		if tid, e := uuid.Parse(targetIDStr); e == nil {
			c.TargetID = tid
		}
		if tid, e := uuid.Parse(templateIDStr); e == nil {
			c.TemplateID = tid
		}
		c.Name = name
		c.Message = msgStr
		c.Link = link
		c.ShortLink = shortLink
		c.Status = status
		c.Permission = permission
		c.UserID, _ = uuid.Parse(userIdStr)
		if abGroup != "" {
			c.ABTestGroup = &abGroup
		}

		campaigns = append(campaigns, c)
	}

	return campaigns, nil
}

// ListABTests returns a summary of all A/B tests for a user
func (s *ABTestService) ListABTests(userID string) ([]ABTestResult, error) {
	rows, err := database.DB.Query(
		`SELECT CAST(ab_test_id AS TEXT) FROM campaigns
		  WHERE CAST(user_id AS TEXT) = ? AND ab_test_id IS NOT NULL
		    AND a_b_test_group IS NOT NULL AND a_b_test_group != ''
		  GROUP BY ab_test_id ORDER BY MAX(created_at) DESC`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var testID string
		if err := rows.Scan(&testID); err == nil && testID != "" {
			ids = append(ids, testID)
		}
	}

	results := make([]ABTestResult, 0, len(ids))
	for _, id := range ids {
		if result, err := s.CompareABResults(id); err == nil {
			results = append(results, *result)
		}
	}
	return results, nil
}

// generateShortCode generates a URL-safe short code
func GenerateShortCode() string {
	u := uuid.New()
	b := u[:6]
	return fmt.Sprintf("%x", b[:])
}

// calculateConversionRate computes conversion rate
func calculateConversionRate(clicks, dataRecords int) float64 {
	if clicks == 0 {
		return 0
	}
	return float64(dataRecords) / float64(clicks) * 100
}

// Helper: get campaign by ID using string concatenation
func getCampaignByID(id string) (*database.Campaign, error) {
	return nil, nil
}

// GetABTestComparison returns comparison data for a specific campaign pair
func (s *ABTestService) GetABTestComparison(campaignID string) (map[string]interface{}, error) {
	campaignUUID, err := uuid.Parse(campaignID)
	if err != nil {
		return nil, fmt.Errorf("invalid campaign ID")
	}

	var abGroup string
	err = database.DB.QueryRow(
		"SELECT COALESCE(a_b_test_group,'') || '' FROM campaigns WHERE id = ?",
		campaignUUID.String()).Scan(&abGroup)
	if err != nil || abGroup == "" {
		return nil, fmt.Errorf("not an A/B test campaign")
	}

	oppositeGroup := ""
	if abGroup == "group_a" {
		oppositeGroup = "group_b"
	} else {
		oppositeGroup = "group_a"
	}

	// Get this group's stats
	var thisClicks, thisData int
	database.DB.QueryRow(
		"SELECT COALESCE(SUM(click_count), 0), COUNT(*) FROM campaigns c "+
			"LEFT JOIN data_records d ON c.id = d.campaign_id "+
			"WHERE c.a_b_test_group = ? AND c.status = 'active'",
		abGroup).Scan(&thisClicks, &thisData)

	// Get opposite group's stats
	var oppositeClicks, oppositeData int
	database.DB.QueryRow(
		"SELECT COALESCE(SUM(click_count), 0), COUNT(*) FROM campaigns c "+
			"LEFT JOIN data_records d ON c.id = d.campaign_id "+
			"WHERE c.a_b_test_group = ? AND c.status = 'active'",
		oppositeGroup).Scan(&oppositeClicks, &oppositeData)

	// Get template names
	var thisTemplateName, oppositeTemplateName string
	database.DB.QueryRow(
		"SELECT t.name FROM campaigns c JOIN templates t ON c.template_id = t.id "+
			"WHERE c.a_b_test_group = ? AND c.status = 'active' LIMIT 1",
		abGroup).Scan(&thisTemplateName)

	database.DB.QueryRow(
		"SELECT t.name FROM campaigns c JOIN templates t ON c.template_id = t.id "+
			"WHERE c.a_b_test_group = ? AND c.status = 'active' LIMIT 1",
		oppositeGroup).Scan(&oppositeTemplateName)

	thisConversion := calculateConversionRate(thisClicks, thisData)
	oppositeConversion := calculateConversionRate(oppositeClicks, oppositeData)

	result := map[string]interface{}{
		"this_group": abGroup,
		"this_stats": map[string]interface{}{
			"clicks":       thisClicks,
			"data_records": thisData,
			"conversion":   thisConversion,
			"template":     thisTemplateName,
		},
		"opposite_group": oppositeGroup,
		"opposite_stats": map[string]interface{}{
			"clicks":       oppositeClicks,
			"data_records": oppositeData,
			"conversion":   oppositeConversion,
			"template":     oppositeTemplateName,
		},
		"total_clicks": thisClicks + oppositeClicks,
	}

	// Determine which is winning
	if thisClicks > oppositeClicks {
		result["leading"] = abGroup
	} else if oppositeClicks > thisClicks {
		result["leading"] = oppositeGroup
	} else {
		result["leading"] = "tie"
	}

	// Get data records timeline for this group
	var timelineData []map[string]interface{}
	rows, err := database.DB.Query(
		"SELECT DATE(d.created_at) as date, COUNT(*) as clicks, COUNT(DISTINCT d.campaign_id) as campaigns "+
			"FROM data_records d "+
			"JOIN campaigns c ON d.campaign_id = c.id "+
			"WHERE c.a_b_test_group = ? "+
			"GROUP BY DATE(d.created_at) ORDER BY date LIMIT 30",
		abGroup)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var dateStr string
			var count int
			var campCount int
			if err := rows.Scan(&dateStr, &count, &campCount); err == nil {
				timelineData = append(timelineData, map[string]interface{}{
					"date":      dateStr,
					"clicks":    count,
					"campaigns": campCount,
				})
			}
		}
	}

	result["timeline"] = timelineData

	// Get device breakdown for this group
	var deviceData []map[string]interface{}
	rows2, err := database.DB.Query(
		"SELECT COALESCE(device_info->>'browser', 'Unknown') as browser, "+
			"COALESCE(device_info->>'os', 'Unknown') as os, COUNT(*) as count "+
			"FROM data_records d "+
			"JOIN campaigns c ON d.campaign_id = c.id "+
			"WHERE c.a_b_test_group = ? "+
			"GROUP BY browser, os ORDER BY count DESC LIMIT 5",
		abGroup)
	if err == nil {
		defer rows2.Close()
		for rows2.Next() {
			var browser, osStr string
			var count int
			if err := rows2.Scan(&browser, &osStr, &count); err == nil {
				deviceData = append(deviceData, map[string]interface{}{
					"browser": browser,
					"os":      osStr,
					"count":   count,
				})
			}
		}
	}

	result["device_breakdown"] = deviceData

	return result, nil
}

// StopABTest stops an A/B test by pausing all its campaigns
func (s *ABTestService) StopABTest(campaignID string) error {
	var abGroup string
	err := database.DB.QueryRow(
		"SELECT COALESCE(a_b_test_group,'') || '' FROM campaigns WHERE id = ?",
		campaignID).Scan(&abGroup)
	if err != nil || abGroup == "" {
		return fmt.Errorf("not an A/B test campaign")
	}

	_, err = database.DB.Exec(
		"UPDATE campaigns SET status = 'paused', updated_at = CURRENT_TIMESTAMP WHERE a_b_test_group = ? AND status = 'active'",
		abGroup)
	if err != nil {
		return err
	}

	log.Info().Str("group", abGroup).Str("campaign_id", campaignID).Msg("A/B test stopped")
	return nil
}

// StopABTestByID pauses both groups of one A/B test without touching other tests.
func (s *ABTestService) StopABTestByID(abTestID string) error {
	if _, err := uuid.Parse(abTestID); err != nil {
		return fmt.Errorf("invalid A/B test ID")
	}
	res, err := database.DB.Exec(
		"UPDATE campaigns SET status = 'paused', updated_at = CURRENT_TIMESTAMP "+
			"WHERE CAST(ab_test_id AS TEXT) = ? AND status = 'active'",
		abTestID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("no active campaigns for this A/B test")
	}
	return nil
}

// RecordABTestData records data for an A/B test campaign
func (s *ABTestService) RecordABTestData(campaignID, ipAddr string, data map[string]interface{}) error {
	// Check if this campaign is part of an A/B test
	var abGroup string
	err := database.DB.QueryRow(
		"SELECT COALESCE(a_b_test_group,'') || '' FROM campaigns WHERE id = ?",
		campaignID).Scan(&abGroup)
	if err != nil || abGroup == "" {
		return nil // Not an A/B test campaign
	}

	// Get device info
	deviceType := "unknown"
	if dt, ok := data["device_type"]; ok {
		if s, ok := dt.(string); ok {
			deviceType = s
		}
	}
	browser := "unknown"
	if b, ok := data["browser"]; ok {
		if s, ok := b.(string); ok {
			browser = s
		}
	}
	os := "unknown"
	if o, ok := data["os"]; ok {
		if s, ok := o.(string); ok {
			os = s
		}
	}

	deviceInfo := fmt.Sprintf(`{"type":"%s","browser":"%s","os":"%s"}`, deviceType, browser, os)
	userAgent := ""
	if ua, ok := data["user_agent"]; ok {
		userAgent = fmt.Sprintf("%s", ua)
	}
	gpsData := "{}"
	if g, ok := data["gps_data"]; ok {
		if gs, ok := g.(string); ok {
			gpsData = gs
		}
	}
	location := "{}"
	if l, ok := data["location"]; ok {
		if ls, ok := l.(string); ok {
			location = ls
		}
	}

	recordUUID := uuid.New()
	_, err = database.DB.Exec(
		`INSERT INTO data_records (id, campaign_id, ip_address, user_agent, device_info, gps_data, location, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		recordUUID.String(), utils.NullIfEmpty(campaignID), ipAddr, userAgent, deviceInfo, gpsData, location)

	if err != nil {
		log.Error().Err(err).Str("campaign_id", campaignID).Str("group", abGroup).Msg("Failed to record A/B test data")
	} else {
		log.Info().Str("campaign_id", campaignID).Str("group", abGroup).Str("ip", ipAddr).Msg("A/B test data recorded")
	}

	return err
}

// GetDeviceData extracts device info from raw values
func GetDeviceData(ipAddr, userAgent string) map[string]interface{} {
	data := map[string]interface{}{
		"ip_address":  ipAddr,
		"user_agent":  userAgent,
		"device_type": "unknown",
		"browser":     "unknown",
		"os":          "unknown",
	}

	// Parse device info from user agent
	ua := strings.ToLower(userAgent)
	if strings.Contains(ua, "iphone") || strings.Contains(ua, "ipad") {
		data["device_type"] = "mobile"
		data["browser"] = "Safari"
		data["os"] = "iOS"
	} else if strings.Contains(ua, "android") {
		data["device_type"] = "mobile"
		data["os"] = "Android"
		if strings.Contains(ua, "chrome") {
			data["browser"] = "Chrome"
		} else if strings.Contains(ua, "safari") {
			data["browser"] = "Chrome"
		}
	} else if strings.Contains(ua, "windows") {
		data["device_type"] = "desktop"
		data["os"] = "Windows"
	} else if strings.Contains(ua, "mac") {
		data["device_type"] = "desktop"
		data["os"] = "macOS"
	}

	return data
}
