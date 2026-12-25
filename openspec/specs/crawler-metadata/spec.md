# crawler-metadata Specification

## Purpose

Public pages are rendered by a framework that pushes content over a realtime channel, so crawlers receive only an application shell. This capability covers what the server states about a page before any script runs: document language, per-page title and description, canonical and social sharing metadata, plus the robots.txt and sitemap.xml that make pages discoverable.

## Requirements

### Requirement: Public pages declare Traditional Chinese

Every HTML page the application serves SHALL declare the document language as `zh-Hant-TW`. This includes the admin pages, whose interface is written in Traditional Chinese.

The declaration SHALL come from the application shell configuration, so that it applies to every page the framework renders and does not depend on any per-page metadata being produced.

#### Scenario: Home page language attribute

- **WHEN** a client requests the home page
- **THEN** the response HTML root element carries `lang="zh-Hant-TW"` and no longer carries `lang="en"`

#### Scenario: History page language attribute

- **WHEN** a client requests the history list page or a dated report view
- **THEN** the response HTML root element carries `lang="zh-Hant-TW"`

#### Scenario: Admin page language attribute

- **WHEN** a client requests an admin page
- **THEN** the response HTML root element carries `lang="zh-Hant-TW"`

#### Scenario: Language applies without per-page metadata

- **WHEN** a client requests a page that produces no per-page metadata, such as an admin page
- **THEN** the response HTML root element still carries `lang="zh-Hant-TW"`

---
### Requirement: Each public page carries its own title and description

Public page HTML responses SHALL carry a `title` element and a `meta name="description"` element whose content identifies that specific page. The title SHALL remain the page's own title after the browser has loaded the application, and SHALL NOT be replaced by a site-wide name.

#### Scenario: Home page reflects the latest report

- **WHEN** a client requests the home page and a report exists
- **THEN** the title contains the latest report headline and the site name
- **AND** the description is derived from that report's overview text with Markdown markup removed

#### Scenario: Dated report view reflects that report

- **WHEN** a client requests the history page with a date query parameter matching a stored report
- **THEN** the title contains that report's headline and the site name

#### Scenario: History list page

- **WHEN** a client requests the history list page without a date query parameter
- **THEN** the title identifies the history listing and the site name

#### Scenario: Conference brief page reflects that brief

- **WHEN** a client requests the conference page with symbol and date query parameters matching a stored brief
- **THEN** the title contains the company name, the words 法說會前預測, and the site name
- **AND** the description is derived from the brief's summary text with Markdown markup removed and bounded like report descriptions

#### Scenario: Conference page for an unknown brief

- **WHEN** a client requests the conference page with parameters matching no stored brief
- **THEN** the title and description fall back to the site defaults and the canonical points at the home page

#### Scenario: Description length is bounded

- **WHEN** a report overview is longer than the description limit
- **THEN** the description is truncated to at most 150 characters and ends with an ellipsis

##### Example: description derivation

| Overview source | Emitted description |
|---|---|
| `## 盤前總覽\n\n台股今日開低走高。` | `台股今日開低走高。` |
| A 400-character overview | First 150 characters followed by `…` |
| Empty overview | Site default description |

#### Scenario: Browser title is not overwritten after connecting

- **WHEN** the browser finishes loading the application on a public page
- **THEN** the document title is still the title that page was served with

---
### Requirement: Public pages carry canonical and social sharing metadata

Public page HTML responses SHALL carry a canonical link and Open Graph and Twitter card metadata built from the resolved site base URL.

#### Scenario: Canonical points at the requested page

- **WHEN** a client requests any public page
- **THEN** the response carries a `link rel="canonical"` whose href is the absolute URL of that page

#### Scenario: Open Graph metadata is complete

- **WHEN** a client requests any public page
- **THEN** the response carries `og:type`, `og:site_name`, `og:title`, `og:description`, `og:url` and `og:locale`
- **AND** `og:url` matches the canonical href
- **AND** `og:locale` is `zh_TW`

#### Scenario: Twitter card metadata is present

- **WHEN** a client requests any public page
- **THEN** the response carries `twitter:card` with the value `summary`

---
### Requirement: Site serves robots.txt

The system SHALL serve `/robots.txt` describing which paths crawlers may fetch and where the sitemap lives.

#### Scenario: robots.txt content

- **WHEN** a client requests `/robots.txt`
- **THEN** the response status is 200 with content type `text/plain`
- **AND** the body disallows `/admin/` and `/api/`
- **AND** the body declares the sitemap using an absolute URL

---
### Requirement: Site serves a sitemap covering every report

The system SHALL serve `/sitemap.xml` listing the home page, the history list page, every stored report, and every stored conference brief page.

#### Scenario: Sitemap lists stored reports

- **WHEN** a client requests `/sitemap.xml` and reports exist
- **THEN** the response status is 200 with content type `application/xml`
- **AND** the body is a `urlset` containing one entry per stored report, each with a `lastmod` value

#### Scenario: Sitemap lists conference brief pages

- **WHEN** a client requests `/sitemap.xml` and conference briefs exist
- **THEN** the body contains one entry per stored brief at the conference page URL with symbol and date query parameters, each with a `lastmod` taken from the brief's updated time

#### Scenario: Sitemap with no reports

- **WHEN** a client requests `/sitemap.xml` and no reports or briefs exist
- **THEN** the response is a valid `urlset` containing the home page and the history list page only

#### Scenario: Sitemap query failure

- **WHEN** the report listing query or the conference listing query fails
- **THEN** the response status is 500 and no partial XML document is written

---
### Requirement: Site base URL resolution

The system SHALL resolve the absolute site base URL used by canonical, Open Graph and sitemap output from configuration first and from request headers otherwise.

#### Scenario: Configured base URL wins

- **WHEN** the `BRIEFAST_SITE_URL` environment variable is set
- **THEN** absolute URLs use that value regardless of request headers

#### Scenario: Forwarded protocol header is honoured

- **WHEN** `BRIEFAST_SITE_URL` is unset and the request carries an `X-Forwarded-Proto` header
- **THEN** absolute URLs use that protocol together with the request host

#### Scenario: Direct connection fallback

- **WHEN** `BRIEFAST_SITE_URL` is unset and no `X-Forwarded-Proto` header is present
- **THEN** absolute URLs use `https` for a TLS connection and `http` otherwise, together with the request host

---
### Requirement: Metadata failures degrade to site defaults

Report lookup failures SHALL NOT turn into page errors.

#### Scenario: Report lookup fails

- **WHEN** the report lookup backing a page's metadata returns an error or finds no report
- **THEN** the page is served with the site default title and description
- **AND** the response status is unchanged

---
### Requirement: Every page links the site icons

Every HTML page the application serves, including the admin pages, SHALL link the browser tab icon and the iOS home screen icon exactly once each. Both files SHALL be embedded in the binary and served from the site root through read-only cacheable URLs with a valid image MIME type and conditional GET support.

The tab icon SHALL contain a separate drawing for 16, 24, 32 and 48 pixels, and every size SHALL keep the grey body-text rules of the mark. The site SHALL NOT offer an SVG tab icon, because browsers prefer it over the ICO and scaling it to 16 pixels blurs those rules.

#### Scenario: Icon links on every page

- **WHEN** a client requests the home page, the history page, the conference page or an admin page
- **THEN** the response head carries one `link rel="icon"` and one `link rel="apple-touch-icon"`
- **AND** requesting each linked URL returns 200 with an image content type

#### Scenario: Icons do not displace per-page metadata

- **WHEN** a client requests any public page
- **THEN** the response still carries that page's own title, description, canonical and Open Graph metadata alongside the icon links

#### Scenario: Unchanged icon is not downloaded again

- **WHEN** a client requests an icon with an `If-None-Match` value matching the served `ETag`
- **THEN** the response status is 304 with no body
