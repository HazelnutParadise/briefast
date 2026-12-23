## ADDED Requirements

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
