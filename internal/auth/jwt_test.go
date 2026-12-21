package auth

import (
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
