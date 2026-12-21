package auth

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWT(t *testing.T) {
	id1 := uuid.New()
	id2 := uuid.New()

	tokenSecret1 := "toketSecret1"
	tokenSecret2 := "toketSecret2"

	jwt1, err := MakeJWT(id1, tokenSecret1, 1*time.Second)
	if err != nil {
		t.Error(err)
	}

	jwt2, err := MakeJWT(id2, tokenSecret2, -1*time.Second)
	if err != nil {
		t.Error(err)
	}

	tests := []struct {
		name        string
		jwt         string
		id          uuid.UUID
		tokenSecret string
		wantErr     bool
	}{
		{
			name:        "Correct jwt",
			jwt:         jwt1,
			id:          id1,
			tokenSecret: tokenSecret1,
			wantErr:     false,
		},
		{
			name:        "Wrong secret",
			jwt:         jwt1,
			id:          id1,
			tokenSecret: tokenSecret2,
			wantErr:     true,
		},
		{
			name:        "Expired",
			jwt:         jwt2,
			id:          id2,
			tokenSecret: tokenSecret2,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := ValidateJWT(tt.jwt, tt.tokenSecret)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateJWT() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && id != tt.id {
				t.Errorf("ValidateJWT() expects %v, got %v", tt.id, id)
			}
		})
	}
}

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name      string
		h         http.Header
		wantToken string
		wantErr   bool
	}{
		{
			name:      "Correct",
			h:         http.Header{"Authorization": {"Bearer 123"}},
			wantToken: "123",
			wantErr:   false,
		},
		{
			name:    "Missing Authorization header",
			h:       http.Header{},
			wantErr: true,
		},
		{
			name:    "Wrong prefix",
			h:       http.Header{"Authorization": {"Basic 123"}},
			wantErr: true,
		},
		{
			name:    "Empty token after Bearer",
			h:       http.Header{"Authorization": {"Bearer "}},
			wantErr: true,
		},
		{
			name:    "No space / malformed",
			h:       http.Header{"Authorization": {"Bearersome-token"}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetBearerToken(tt.h)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetBearerToken() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && got != tt.wantToken {
				t.Errorf("GetBearerToken() got %v, want %v", got, tt.wantToken)
			}
		})
	}

}
