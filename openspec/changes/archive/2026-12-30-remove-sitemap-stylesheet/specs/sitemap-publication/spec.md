# Spec Delta

## MODIFIED Requirements

### Requirement: Canonical sitemap index publication

The system SHALL publish a valid XML sitemap index at `/sitemap.xml`. The index SHALL reference only same-origin child sitemap URLs beneath `/sitemap/`, and every referenced child sitemap SHALL be retrievable as valid XML. The index and child sitemaps SHALL NOT reference a stylesheet.

#### Scenario: Crawler retrieves the sitemap index

- **WHEN** a crawler requests `/sitemap.xml`
- **THEN** it receives a successful XML sitemap index response that references the published child sitemap URLs.

#### Scenario: Crawler follows a child sitemap reference

- **WHEN** a crawler requests a child sitemap URL named by the index
- **THEN** it receives the corresponding successful XML URL-set response.

#### Scenario: Browser opens a sitemap

- **WHEN** a browser opens the sitemap index or a child sitemap
- **THEN** it receives the same XML as a crawler, without a stylesheet reference.

## REMOVED Requirements

### Requirement: Browser-readable sitemap presentation

**Reason**: Browsers are removing XSLT, which the styled view depends on, and crawlers do not use it.

**Migration**: None. The XML sitemap data and URLs are unchanged, and browsers show their own XML view.
