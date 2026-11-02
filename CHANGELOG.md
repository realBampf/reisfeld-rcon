# Changelog

## 0.10.0

- German/English UI selector with browser persistence; preserves open form drafts.
- Neutral product and new-install container names; development credit remains in the footer.
- Complete Linux/amd64 installation package with prebuilt image and checksums.
- Optional Docker bootstrap for Ubuntu 22.04/24.04 using the official repository.
- Private credential setup, safe dry-run defaults, explicit activation modes.
- Data-preserving updates with image rollback, consistent backup and restore.
- English and German installation guides, clean source export and CI checks.
- Seeding transition announcements now respect dry-run and observation modes.
- Generic Discord defaults replace the previous community-specific fallback.
- Monitor pages also use document scrolling on desktop, keeping the lower VIP
  tables reachable below the operations overview.
- Includes the mobile scrolling/layout fixes, persistent VIP jobs, manual VIP
  protection, player-name display and RCON timeout/recovery fixes from 0.9.x.

General monitor configuration hot reload remains incomplete; the UI and guides
state this. Chat configuration reload is available.
