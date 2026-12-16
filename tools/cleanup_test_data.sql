-- Remove test/deploy noise from production without touching real campaigns.
-- Run with:
--   PGPASSWORD=... psql -h 127.0.0.1 -U spider_bot -d spider_bot -f tools/cleanup_test_data.sql
--
-- Keeps the real zero-click campaigns (Soft-Sexy, Asian) and the pinned
-- verification campaign. The deploy verifier now deletes its own campaign;
-- this script removes historical rows and test zero-click campaigns.

BEGIN;

-- Phishing campaigns created by deploy verification / smoke tests.
DELETE FROM data_records
 WHERE campaign_id IN (
   SELECT id FROM campaigns
    WHERE name LIKE 'Prod verify%'
       OR name LIKE 'smoke%'
       OR name LIKE 'Test %'
       OR name LIKE 'E2E A/B%'
 );
DELETE FROM campaigns
 WHERE name LIKE 'Prod verify%'
    OR name LIKE 'smoke%'
    OR name LIKE 'Test %'
    OR name LIKE 'E2E A/B%';

-- Old zero-click test campaigns, including already soft-deleted "pin check".
DELETE FROM zero_click_events
 WHERE campaign_id IN (
   SELECT id FROM zero_click_campaigns
    WHERE name = 'deploy zc'
       OR name = 'pin check'
       OR name = 'ยืนยันระบบส่งภาพ'
       OR name LIKE 'ทดสอบ%'
 );
DELETE FROM data_records
 WHERE zero_campaign_id IN (
   SELECT id FROM zero_click_campaigns
    WHERE name = 'deploy zc'
       OR name = 'pin check'
       OR name = 'ยืนยันระบบส่งภาพ'
       OR name LIKE 'ทดสอบ%'
 );
DELETE FROM zero_click_campaigns
 WHERE name = 'deploy zc'
    OR name = 'pin check'
    OR name = 'ยืนยันระบบส่งภาพ'
    OR name LIKE 'ทดสอบ%';

COMMIT;
