#!/bin/bash
# Integration test for Manage Feed Subscriptions MVP

set -e

API_URL="http://localhost:8080"

echo "🧪 Integration Test: MVP Acceptance Scenarios"
echo "=============================================="

# Test 1: Empty list on startup
echo ""
echo "Test 1: GET /subscriptions should return empty list"
RESPONSE=$(curl -s "$API_URL/subscriptions")
if echo "$RESPONSE" | grep -q '"subscriptions":\[\]'; then
  echo "✅ Empty list verified"
else
  echo "❌ Expected empty list"
  exit 1
fi

# Test 2: Add first subscription
echo ""
echo "Test 2: POST /subscriptions with first URL"
RESPONSE=$(curl -s -X POST "$API_URL/subscriptions" \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example1.com/feed"}')
if echo "$RESPONSE" | grep -q '"id"'; then
  echo "✅ First subscription added"
else
  echo "❌ Failed to add subscription"
  exit 1
fi

# Test 3: Add second subscription
echo ""
echo "Test 3: POST /subscriptions with second URL"
RESPONSE=$(curl -s -X POST "$API_URL/subscriptions" \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example2.com/feed"}')
if echo "$RESPONSE" | grep -q '"id"'; then
  echo "✅ Second subscription added"
else
  echo "❌ Failed to add second subscription"
  exit 1
fi

# Test 4: Verify both subscriptions
echo ""
echo "Test 4: GET /subscriptions should return both URLs"
RESPONSE=$(curl -s "$API_URL/subscriptions")
if echo "$RESPONSE" | grep -q "example1.com" && echo "$RESPONSE" | grep -q "example2.com"; then
  echo "✅ Both subscriptions present"
else
  echo "❌ Missing subscriptions"
  exit 1
fi

# Test 5: Add duplicate URL
echo ""
echo "Test 5: POST /subscriptions with duplicate URL (creates separate entry)"
RESPONSE=$(curl -s -X POST "$API_URL/subscriptions" \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example1.com/feed"}')
if echo "$RESPONSE" | grep -q '"id"'; then
  echo "✅ Duplicate URL added as separate entry"
else
  echo "❌ Failed to add duplicate"
  exit 1
fi

# Test 6: Verify 3 entries
echo ""
echo "Test 6: GET /subscriptions should return 3 entries"
RESPONSE=$(curl -s "$API_URL/subscriptions")
COUNT=$(echo "$RESPONSE" | grep -o '"id"' | wc -l)
if [ "$COUNT" -eq 3 ]; then
  echo "✅ All 3 subscriptions in list"
else
  echo "❌ Expected 3 subscriptions, got $COUNT"
  exit 1
fi

# Test 7: Reject empty URL
echo ""
echo "Test 7: POST /subscriptions with empty URL (should reject)"
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$API_URL/subscriptions" \
  -H "Content-Type: application/json" \
  -d '{"url": ""}')
if [ "$HTTP_CODE" = "400" ]; then
  echo "✅ Empty URL rejected with HTTP 400"
else
  echo "❌ Expected HTTP 400, got $HTTP_CODE"
  exit 1
fi

# Test 8: Reject whitespace-only
echo ""
echo "Test 8: POST /subscriptions with whitespace-only URL (should reject)"
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$API_URL/subscriptions" \
  -H "Content-Type: application/json" \
  -d '{"url": "   "}')
if [ "$HTTP_CODE" = "400" ]; then
  echo "✅ Whitespace-only rejected with HTTP 400"
else
  echo "❌ Expected HTTP 400, got $HTTP_CODE"
  exit 1
fi

# Test 9: Text rendering
echo ""
echo "Test 9: POST /subscriptions with text that looks like HTML"
RESPONSE=$(curl -s -X POST "$API_URL/subscriptions" \
  -H "Content-Type: application/json" \
  -d '{"url": "example.com with <html> tags"}')
if echo "$RESPONSE" | grep -q "example.com with"; then
  echo "✅ Text-like markup returned unchanged"
else
  echo "❌ Text not preserved"
  exit 1
fi

echo ""
echo "=============================================="
echo "✅ All acceptance tests PASSED!"
echo ""
echo "MVP Scenarios Verified:"
echo "  ✅ Scenario 1: Empty list on startup"
echo "  ✅ Scenario 2: Add one subscription"
echo "  ✅ Scenario 3: Add multiple subscriptions"
echo "  ✅ Scenario 4: Duplicate URLs stored separately"
echo "  ✅ Scenario 5: Empty submission rejected"
echo "  ✅ Scenario 6: Text rendered as-is (no HTML execution)"
echo "  ✅ Scenario 7: Whitespace-only rejection"
