package utils

import "testing"

func TestInitJWTSecret(t *testing.T) {
	tests := []struct {
		name, secret, env string
		wantErr           bool
	}{
		{"random secret when unset", "", "", false},
		{"required in production", "", "production", true},
		{"too short", "short", "", true},
		{"long enough", "0123456789abcdef0123456789abcdef", "production", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("JWT_SECRET", tt.secret)
			t.Setenv("ENV", tt.env)
			if err := InitJWTSecret(); (err != nil) != tt.wantErr {
				t.Fatalf("InitJWTSecret() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTokensIssuedTogetherAreDifferent(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	t.Setenv("ENV", "")
	if err := InitJWTSecret(); err != nil {
		t.Fatal(err)
	}
	first, err := GenerateTokenPair(1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := GenerateTokenPair(1)
	if err != nil {
		t.Fatal(err)
	}
	if first.RefreshToken == second.RefreshToken || first.AccessToken == second.AccessToken {
		t.Fatal("two token pairs for the same user must not be equal")
	}
}
