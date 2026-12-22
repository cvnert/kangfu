package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/pbkdf2"
)

type User struct {
	ID          string  `json:"id"`
	Username    string  `json:"username"`
	Role        string  `json:"role"`
	DisplayName string  `json:"display_name"`
	StudentID   *string `json:"student_id,omitempty"`
}

func HashPassword(password string) string {
	salt := []byte("rehab-platform-static-salt")
	digest := pbkdf2.Key([]byte(password), salt, 180000, 32, sha256.New)
	return base64.RawURLEncoding.EncodeToString(digest)
}

func VerifyPassword(password, encoded string) bool {
	return hmac.Equal([]byte(HashPassword(password)), []byte(encoded))
}

func IssueToken(secret string, user User, ttl time.Duration) string {
	payload := map[string]any{"sub": user.ID, "username": user.Username, "role": user.Role, "student_id": user.StudentID, "exp": time.Now().Add(ttl).Unix()}
	raw, _ := json.Marshal(payload)
	part := base64.RawURLEncoding.EncodeToString(raw)
	h := hmac.New(sha256.New, []byte(secret))
	_, _ = h.Write([]byte(part))
	return part + "." + fmt.Sprintf("%x", h.Sum(nil))
}

func DecodeToken(secret, token string) (map[string]any, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return nil, errors.New("invalid token")
	}
	h := hmac.New(sha256.New, []byte(secret))
	_, _ = h.Write([]byte(parts[0]))
	expected := fmt.Sprintf("%x", h.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(parts[1])) {
		return nil, errors.New("invalid signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, err
	}
	var payload map[string]any
	if err = json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	exp, _ := payload["exp"].(float64)
	if exp < float64(time.Now().Unix()) {
		return nil, errors.New("expired token")
	}
	return payload, nil
}

func Role(payload map[string]any, roles ...string) bool {
	role, _ := payload["role"].(string)
	for _, allowed := range roles {
		if role == allowed {
			return true
		}
	}
	return false
}

func StudentID(payload map[string]any) string {
	if value, ok := payload["student_id"].(string); ok {
		return value
	}
	return ""
}
