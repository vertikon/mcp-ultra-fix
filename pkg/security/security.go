package security

type AuthResult struct {
	Allowed bool
	UserID  string
}

// VerifyJWT validates JWT token (stub - implement with your JWKS/issuer)
func VerifyJWT(token string) (AuthResult, error) {
	// TODO: Implement real JWT validation
	return AuthResult{Allowed: true, UserID: "unknown"}, nil
}
