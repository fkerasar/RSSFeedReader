#!/bin/bash
# Integration test for Manage Feed Subscriptions MVP
# Tests the complete flow: submit URLs via API, verify list updates

set -e

API_URL="http://localhost:8080"
TEST_URLS=(
  "https://devblogs.microsoft.com/dotnet/feed/"
  "https://example.com/rss"
  "https://golang.org/blog/feed.xml"
)

echo "🧪 Integration Test: MVP Acceptance Scenarios"
echo "=============================================="

# Test 1: Empty list on startup
echo ""
echo "Test 1: GET /subscriptions should return empty list"
RESPONSE=$(curl -s "$API_URL/subscriptions")
COUNT=$(echo "$RESPONSE" | grep -o '"id"' | wc -l)
if [ "$COUNT" -eq 0 ]; then
  echo "✅ Empty list verified"
else
  echo "❌ Expected empty list, got $COUNT subscriptions"
  exit 1
fi

# Test 2: Add first subscription
echo ""
echo "Test 2: POST /subscriptions with first URL"
RESPONSE=$(curl -s -X POST "$API_URL/subscriptions" \
  -H "Content-Type: application/json" \
  -d "{\"url\": \"${TEST_URLS[0]}\"}")
ID=$(echo "$RESPONSE" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
if [ -n "$ID" ]; then
  echo "✅ First subscription added with ID: $ID"
else
  echo "❌ Failed to add first subscription"
  exit 1
fi

# Test 3: Add second subscription
echo ""
echo "Test 3: POST /subscriptions with second URL"
RESPONSE=$(curl -s -X POST "$API_URL/subscriptions" \
  -H "Content-Type: application/json" \
  -d "{\"url\": \"${TEST_URLS[1]}\"}")
if echo "$RESPONSE" | grep -q '"id"'; then
  echo "✅ Second subscription added"
else
  echo "❌ Failed to add second subscription"
  exit 1
fi

# Test 4: Verify both subscriptions in list
echo ""
echo "Test 4: GET /subscriptions should return both URLs"
RESPONSE=$(curl -s "$API_URL/subscriptions")
if echo "$RESPONSE" | grep -q "${TEST_URLS[0]}" && echo "$RESPONSE" | grep -q "${TEST_URLS[1]}"; then
  echo "✅ Both subscriptions present in list"
else
  echo "❌ Missing subscriptions in list"
  exit 1
fi

# Test 5: Add duplicate URL
echo ""
echo "Test 5: POST /subscriptions with duplicate URL (should create separate entry)"
RESPONSE=$(curl -s -X POST "$API_URL/subscriptions" \
  -H "Content-Type: application/json" \
  -d "{\"url\": \"${TEST_URLS[0]}\"}")
if echo "$RESPONSE" | grep -q '"id"'; then
  echo "✅ Duplicate URL added as separate entry"
else
  echo "❌ Failed to add duplicate URL"
  exit 1
fi

# Test 6: Verify 3 subscriptions in list (2 unique + 1 duplicate)
echo ""
echo "Test 6: GET /subscriptions should return 3 entries"
RESPONSE=$(curl -s "$API_URL/subscriptions")
COUNT=$(echo "$RESPONSE" | grep -o '"id"' | wc -l)
if [ "$COUNT" -eq 3 ]; then
  echo "✅ All 3 subscriptions in list (2 unique URLs, 1 duplicate)"
else
  echo "❌ Expected 3 subscriptions, got $COUNT"
  exit 1
fi

# Test 7: Empty submission should be rejected
echo ""
echo "Test 7: POST /subscriptions with empty URL (should reject)"
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$API_URL/subscriptions" \
  -H "Content-Type: application/json" \
  -d "{\"url\": \"\"}")
if [ "$HTTP_CODE" = "400" ]; then
  echo "✅ Empty URL correctly rejected with HTTP 400"
else
  echo "❌ Expected HTTP 400, got $HTTP_CODE"
  exit 1
fi

# Test 8: Whitespace-only submission should be rejected
echo ""
echo "Test 8: POST /subscriptions with whitespace-only URL (should reject)"
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$API_URL/subscriptions" \
  -H "Content-Type: application/json" \
  -d "{\"url\": \"   \"}")
if [ "$HTTP_CODE" = "400" ]; then
  echo "✅ Whitespace-only URL correctly rejected with HTTP 400"
else
  echo "❌ Expected HTTP 400, got $HTTP_CODE"
  exit 1
fi

# Test 9: Markup-like text should be returned as-is
echo ""
echo "Test 9: POST /subscriptions with markup-like text (should return as-is)"
MARKUP="<script>alert('test')</script>"
RESPONSE=$(curl -s -X POST "$API_URL/subscriptions" \
  -H "Content-Type: application/json" \
  -d "{\"url\": \"$MARKUP\"}")
if echo "$RESPONSE" | grep -q "$MARKUP"; then
  echo "✅ Markup-like text returned unchanged"
else
  echo "❌ Markup-like text was not preserved"
  exit 1
fi

echo ""
echo "=============================================="
echo "✅ All integration tests PASSED!"
echo ""
echo "MVP Acceptance Scenarios Verified:"
echo "  ✅ Scenario 1: Empty list on startup"
echo "  ✅ Scenario 2: Add one subscription"
echo "  ✅ Scenario 3: Add multiple subscriptions"
echo "  ✅ Scenario 4: Duplicate URLs stored separately"
echo "  ✅ Scenario 5: Empty submission rejected"
echo "  ✅ Scenario 6: Markup-like text rendered safely"
echo "  ✅ Scenario 7: Whitespace-only rejection (bonus)"
