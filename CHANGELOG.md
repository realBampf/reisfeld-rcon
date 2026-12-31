# Changelog

## Unreleased - 2026-12-31

- Replace Qonzer sponsorship branding with the Reisegruppe Reisfeld emblem in
  the dashboard header, including the responsive mobile layout.
- Remove malformed duplicate translation entries and use clean German and
  English response controls, including copy success and failure feedback.
- Add regression coverage for the response-control translations. No server
  settings, RCON commands, monitors or player data behavior changed.

Vote4Map verification covers simulated ballots and rotation. The live admin
notice check described below does not verify end-to-end voting or map changes
on a live server. See [operating notes](docs/VOTE4MAP.md).

## Additional changes since public 0.10.0

- Include Khe Sanh in the seven-map Warfare pool and add live monitor settings
  with validation and confirmation from the running workers.
- Report reward mode from worker feedback and guard reward phase changes
  when player thresholds change across restarts.

## 0.11.3 — 2026-12-09

- Separate current Vote4Map worker health from finished ballot outcomes. A past
  blocked write no longer keeps the live monitor in error after live activation.
- Preserve finished votes, winners and errors under a labelled last-ballot detail;
  current counters and leader only describe an active ballot. Current RCON errors,
  stale data and pending write failures remain visible. No voting or write changes.
- Build-time unit tests use temporary in-memory scratch storage to avoid Docker
  overlay filesystem fsync stalls; production database durability is unchanged.

## 0.11.2 — 2026-12-09

- Vote4Map adds `MessageAllPlayers` admin notices alongside existing broadcasts:
  voting start, two minutes later, one minute before closing and the final result.
- Notices show the actual numbered candidates, chat commands and final counts;
  a locked mapsequence is explicitly distinguished from a confirmed next map.
- Persist notice attempts to avoid duplicate pop-ups after restart; voting rules,
  existing configuration, broadcasts and mapsequence write gate remain unchanged.
- Live-tested `MessageAllPlayers(Message)`: the operator confirmed the top-right
  admin window and explicitly selected this presentation for Vote4Map.

## 0.11.1 — 2026-12-09

- Vote4Map uses one document-level vertical scrollbar on desktop and mobile;
  its tables retain horizontal scrolling. Scoped layout overrides preserve other tabs.
- Removed clipped detail panels and reduced dashboard spacing; long labels wrap
  correctly at small window sizes and high browser zoom.
- Localized Vote4Map statuses, priority reasons and controls in German/English,
  preserving unsaved form values during language changes.
- Display priorities with at most two decimal places and use “Not yet recorded”
  for maps whose play history has not yet been observed.
- Verified 30 Chromium viewport/real-zoom combinations and existing tab layouts.
  No voting, RCON or seeding behavior changes.

## 0.11.0 — 2026-12-09

- Versioned Linux/amd64 release package includes Vote4Map operating notes,
  all frontend checks, source commit/build metadata and SHA256 checksums.

- Integrated durable Vote4Map worker in the existing web process/container.
- Round-first rotation priorities, recent/current exclusions, automatic Warfare
  pool, unsuccessful-nomination bonus and guaranteed oldest ballot place.
- Automatic and manual ballots, private ID-based voting, vote changes, chat
  deduplication/cooldowns, English/German configurable messages and reminders.
- SQLite history, audit events, restart recovery, verified transient sequence
  changes with bounded retries and an explicit environment write gate.
- Vote4Map live dashboard, history table, candidate preview, settings, temporary
  exclusions, guarded reset and side-effect-free simulation.
- Regression/integration tests and two documented 1,000-round simulations.
  Majority voting intentionally cannot guarantee actual play of every map.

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
