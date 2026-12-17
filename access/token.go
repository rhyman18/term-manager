package access

import (
	"context"
	"crypto/rand"
	"encoding/base64"

	"go.laravel.com/config"

	"app/store"
)

const tokenSetting = "login_token"

func Token(ctx context.Context) (string, error) {
	return store.EnsureSetting(ctx, tokenSetting, base64.RawURLEncoding.EncodeToString(randomBytes(32)))
}

func LoginURL(ctx context.Context) (string, error) {
	token, err := Token(ctx)
	if err != nil {
		return "", err
	}

	return config.From(ctx).App.URL + "/auth?t=" + token, nil
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)

	return b
}
