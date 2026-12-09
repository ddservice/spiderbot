"""Make campaign_id nullable in every INSERT that can receive an empty id."""
from pathlib import Path

REPLACEMENTS = {
    r"M:\PZ\internal\handlers\campaign_handler.go": [
        ("recordUUID.String(), campaignID, ipAddr, userAgent,",
         "recordUUID.String(), utils.NullIfEmpty(campaignID), ipAddr, userAgent,"),
        ("recordUUID.String(), campaignID, ipAddr, userAgent, deviceInfo, gpsJSON, locJSON,",
         "recordUUID.String(), utils.NullIfEmpty(campaignID), ipAddr, userAgent, deviceInfo, gpsJSON, locJSON,"),
        ("recordUUID.String(), campaignID, ipAddr, userAgent, string(cameraJSON),",
         "recordUUID.String(), utils.NullIfEmpty(campaignID), ipAddr, userAgent, string(cameraJSON),"),
        ("recordUUID.String(), campaignID, ipAddr, userAgent, deviceInfo, gpsData,",
         "recordUUID.String(), utils.NullIfEmpty(campaignID), ipAddr, userAgent, deviceInfo, gpsData,"),
    ],
    r"M:\PZ\internal\services\ab_test_service.go": [
        ("recordUUID.String(), campaignID, ipAddr, userAgent, deviceInfo, gpsData, location)",
         "recordUUID.String(), utils.NullIfEmpty(campaignID), ipAddr, userAgent, deviceInfo, gpsData, location)"),
    ],
    r"M:\PZ\internal\services\channel_delivery_service.go": [
        ("eventID, campaignID)", "eventID, utils.NullIfEmpty(campaignID))"),
        ("uuid.New().String(), campaignID)", "uuid.New().String(), utils.NullIfEmpty(campaignID))"),
    ],
    r"M:\PZ\internal\services\zero_click_service.go": [
        ("eventID.String(), campaignID, ipAddr, userAgent, deviceInfo, location)",
         "eventID.String(), utils.NullIfEmpty(campaignID), ipAddr, userAgent, deviceInfo, location)"),
        ("uuid.New().String(), campaignID, ipAddr)", "uuid.New().String(), utils.NullIfEmpty(campaignID), ipAddr)"),
        ("eventID.String(), campaignID, ipAddr, userAgent, deviceInfo, location, eventType)",
         "eventID.String(), utils.NullIfEmpty(campaignID), ipAddr, userAgent, deviceInfo, location, eventType)"),
    ],
}

for path, pairs in REPLACEMENTS.items():
    p = Path(path)
    text = p.read_text(encoding="utf-8")
    changed = 0
    for old, new in pairs:
        if old in text:
            text = text.replace(old, new)
            changed += 1
        else:
            print(f"NOT FOUND in {p.name}: {old[:60]}")
    # ensure utils import exists
    if "spider-bot/internal/utils" not in text:
        text = text.replace(
            '\t"spider-bot/internal/database"',
            '\t"spider-bot/internal/database"\n\t"spider-bot/internal/utils"',
            1,
        )
    p.write_text(text, encoding="utf-8")
    print(f"{p.name}: {changed}/{len(pairs)} call sites")
