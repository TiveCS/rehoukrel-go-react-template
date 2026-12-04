# Auth service review checklist

File: `backend/api/auth/auth_service.go`
Tick items as you fix them. IDs are stable: R = RefreshToken handler, S = sign-in,
U = sign-up, F = refreshSession, H = helpers, P = package, N = not built yet.

**Progress: 14 / 39**

Suggested order: F5 → R1 → S7/U8/F9 → U6/U7 → S6/U5 (with N1) → U4 (with N4)

## RefreshToken handler (L31–33)

- [ ] **R1** L32 `panic("unimplemented")` → call `refreshSession`
- [ ] **R2** Read User-Agent and pass it to `refreshSession`
- [ ] **R3** Decide: refresh token in request body (readable by JS, XSS risk) or HttpOnly cookie

## CredentialSignIn (L36–66)

- [x] **S1** Unknown email still runs a bcrypt compare against `dummyHash` (timing attack)
- [x] **S2** Same error for unknown email and wrong password
- [x] **S3** Not-found check before the bcrypt compare
- [x] **S4** Email lowercased and trimmed
- [x] **S5** `G[entities.Account]` (no pointer) + `ErrRecordNotFound` check
- [ ] **S6** `AccessToken: account.ID.String()` is a placeholder → real JWT
- [ ] **S7** Raw errors returned to client (L49, L59) → log them, return `CodeInternal`
- [ ] **S8** User agent passed as `""` (L57)
- [ ] **S9** Nit: `"invalid email or password"` written twice → one shared error variable

## CredentialSignUp (L69–117)

- [x] **U1** FK bug fixed (`err` overwritten by bcrypt → empty User → zero `user_id`)
- [x] **U2** Email normalized, name trimmed
- [x] **U3** `G[T]` without pointer (not-found no longer gives a non-nil empty struct)
- [ ] **U4** Account takeover: signup links to an existing User without email verification
- [ ] **U5** Access token is a placeholder → JWT
- [ ] **U6** No session / refresh token created, but proto marks `refresh_token` required
- [ ] **U7** Race on duplicate email: no unique index on Account `(provider, email)`
- [ ] **U8** Raw errors returned to client (L77, L88, L99, L111)
- [ ] **U9** bcrypt limit is 72 _bytes_; proto checks characters → `max_bytes: 72`
- [ ] **U10** Nit: `acc.ID != uuid.Nil` → `err == nil` is clearer

## refreshSession (L185–256)

- [x] **F1** Returns the new token (no longer thrown away)
- [x] **F2** New session copies `FamilyID` and `ExpiresAt` from the old one
- [x] **F3** `UsedAt.IsNull()` in WHERE + `rows == 0` check against the race
- [x] **F4** Revoked, expired and already-used checks in place
- [ ] **F5** Revoke inside the transaction is rolled back by the returned error (L241–246) → sentinel `errTokenReused`, revoke after the transaction
- [ ] **F6** `errors.New` reaches the client as `CodeUnknown` → `CodeUnauthenticated`
- [ ] **F7** Variable `newSession` shadows function `newSession` (L220) → rename it
- [ ] **F8** Mixed `=` / `:=` inside the transaction closure → pick one
- [ ] **F9** Raw errors returned to client (L190, L210, L217, L252)
- [ ] **F10** Error message style (lowercase, no punctuation, no "please login")
- [ ] **F11** Design: two tabs refreshing at once revokes the family → optional grace window

## Helpers

- [x] **H1** `generateRefreshToken` rename (variable no longer shadows function)
- [x] **H2** `base64.RawURLEncoding` (cookie-safe)
- [x] **H3** `prepareSessionPayload` removed
- [x] **H4** `revokeSessions`: dead `ErrRecordNotFound` check removed
- [ ] **H5** `newExpiryTime` returns `*time.Time` for no reason → return `time.Time`
- [ ] **H6** `revokeSessions`: `if err != nil { return err }; return nil` → `return err`
- [ ] **H7** `dummyHash` ignores its error (acceptable, low priority)

## Package

- [ ] **P1** `package api` in folder `api/auth` → `package auth`

## Not built yet

- [ ] **N1** JWT signing (Ed25519) + JWKS endpoint
- [ ] **N2** JWT verify interceptor
- [ ] **N3** SignOut (revoke family)
- [ ] **N4** Email verification (unblocks U4)
- [ ] **N5** Expired session cleanup
- [ ] **N6** Tests
