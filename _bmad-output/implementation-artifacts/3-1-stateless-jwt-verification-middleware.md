# Story 3.1: Stateless JWT Verification Middleware

Status: review

## Implementation

Created `internal/middleware/jwt.go` with:
- JWTAuth middleware supporting RS256/HS256 algorithms
- Claims extraction (tenant_id, role)
- Error responses: YAS-AUTH001 (missing token), YAS-AUTH002 (invalid token)

## File List

- `internal/middleware/jwt.go`
- `internal/middleware/jwt_test.go`
