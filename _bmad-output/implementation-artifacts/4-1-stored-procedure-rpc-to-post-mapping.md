# Story 4.1: Stored Procedure (RPC) to POST Mapping

Status: review

## Implementation

Created `internal/api/rpc.go` with:
- POST /api/rpc/:sp_name endpoint
- JSON body mapping to SP parameters
- Error handling: YAS-RPC001 (not found), YAS-RPC002 (param mismatch)
- Result set collection from SP output

## File List

- `internal/api/rpc.go`
