# Story 5.1: Console Shell & Layout Foundation

Status: review

## Implementation

Created `internal/api/console.go` with embedded HTML/CSS/JS:
- 60/40 split-pane layout
- Cyber Cyan dark theme
- Collapsible sidebar for schema browsing
- Responsive design (collapses to single pane < 768px)
- Environment indicator bar (Dev: Cyan, Staging: Amber, Prod: Red)
- JetBrains Mono for code regions

## File List

- `internal/api/console.go`
