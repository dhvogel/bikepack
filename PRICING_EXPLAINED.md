# How Accommodation Prices Are Fetched

## Current Method

Prices are extracted from **OpenStreetMap (OSM)** tags. Here's how it works:

### 1. **OSM Tag Extraction**
The system looks for price information in OSM tags like:
- `fee` - General fee
- `camping:fee` - Camping-specific fee
- `fee:overnight` - Overnight fee
- `fee:per_night` - Per night fee
- `fee:per_person` - Per person fee
- `fee:per_site` - Per site fee (for campgrounds)
- And many more variations...

### 2. **Price Parsing**
The system extracts numeric values from various formats:
- `"15"` → $15
- `"$15"` → $15
- `"15 USD"` → $15
- `"15.00"` → $15

### 3. **Fallback Estimates**
When OSM doesn't have price data, the system provides **rough estimates** based on accommodation type:
- **Campgrounds**: ~$20/night (est.)
- **Hostels**: ~$30/night (est.)
- **Hotels**: ~$80/night (est.)
- **B&Bs**: ~$90/night (est.)
- **Apartments**: ~$100/night (est.)

**Note**: Estimates are marked with "(est.)" in the UI.

## Why Most Accommodations Don't Have Prices

**OpenStreetMap is community-edited** and price information is:
- **Optional** - Many contributors don't add prices
- **Inconsistent** - Different regions use different tags
- **Outdated** - Prices change but OSM data may not be updated

## Limitations

1. **OSM Coverage**: Only ~10-20% of accommodations have price tags
2. **Currency**: Assumes USD (no conversion yet)
3. **Accuracy**: Estimates are rough averages, not actual prices
4. **No Real-Time**: OSM prices may be outdated

## Future Improvements

### Option 1: External APIs (Recommended)
- **Google Places API**: Real-time prices, but requires API key and costs money
- **Booking.com API**: Comprehensive pricing, but requires partnership
- **Airbnb API**: Good for alternative accommodations, but limited access

### Option 2: Web Scraping
- Scrape accommodation websites for prices
- **Pros**: Free, real-time
- **Cons**: Fragile (breaks when sites change), legal concerns, rate limiting

### Option 3: User Contributions
- Allow users to add/update prices
- **Pros**: Community-driven, accurate
- **Cons**: Requires moderation, may be sparse initially

### Option 4: Hybrid Approach
- Use OSM when available
- Fall back to estimates
- Allow users to override with actual prices
- Optionally integrate with booking APIs for premium features

## Current Status

✅ **Working**: OSM price extraction, fallback estimates  
⚠️ **Limited**: Only ~10-20% of accommodations have real prices  
🔮 **Future**: Could add external APIs or user contributions

## How to Improve Price Coverage

1. **Contribute to OSM**: Add `fee` tags to accommodations you know
2. **Use Estimates**: The system provides rough estimates when prices aren't available
3. **Check Websites**: Click accommodation links to see actual prices
4. **Report Issues**: Let us know if you find accommodations with incorrect prices

