package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type TelegramWebAppUser struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
}

type TelegramWebAppAuth struct {
	TelegramID int64
	Name       string
	AuthDate   time.Time
}

func VerifyTelegramWebAppInitData(initData string, botToken string) (TelegramWebAppAuth, error) {
	// initData is a querystring from Telegram, e.g. "query_id=...&user=...&auth_date=...&hash=..."
	vals, err := url.ParseQuery(initData)
	if err != nil {
		return TelegramWebAppAuth{}, err
	}
	hash := vals.Get("hash")
	if hash == "" {
		return TelegramWebAppAuth{}, errors.New("missing hash")
	}

	type kv struct{ k, v string }
	var pairs []kv
	for k := range vals {
		if k == "hash" {
			continue
		}
		pairs = append(pairs, kv{k: k, v: vals.Get(k)})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].k < pairs[j].k })

	var b strings.Builder
	for i, p := range pairs {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(p.k)
		b.WriteByte('=')
		b.WriteString(p.v)
	}
	dataCheckString := b.String()

	secretKey := hmacSHA256([]byte("WebAppData"), []byte(botToken))
	calculated := hmacSHA256(secretKey, []byte(dataCheckString))
	calculatedHex := hex.EncodeToString(calculated)
	if !hmac.Equal([]byte(strings.ToLower(hash)), []byte(strings.ToLower(calculatedHex))) {
		return TelegramWebAppAuth{}, errors.New("hash mismatch")
	}

	authDateUnix, err := strconv.ParseInt(vals.Get("auth_date"), 10, 64)
	if err != nil {
		return TelegramWebAppAuth{}, errors.New("invalid auth_date")
	}
	authDate := time.Unix(authDateUnix, 0)
	if time.Since(authDate) > 24*time.Hour {
		return TelegramWebAppAuth{}, errors.New("auth_date too old")
	}

	var u TelegramWebAppUser
	if err := json.Unmarshal([]byte(vals.Get("user")), &u); err != nil {
		return TelegramWebAppAuth{}, errors.New("invalid user")
	}
	name := strings.TrimSpace(strings.TrimSpace(u.FirstName + " " + u.LastName))
	if name == "" && u.Username != "" {
		name = u.Username
	}
	if u.ID <= 0 || name == "" {
		return TelegramWebAppAuth{}, errors.New("invalid user payload")
	}
	return TelegramWebAppAuth{TelegramID: u.ID, Name: name, AuthDate: authDate}, nil
}

func hmacSHA256(key, data []byte) []byte {
	m := hmac.New(sha256.New, key)
	_, _ = m.Write(data)
	return m.Sum(nil)
}

