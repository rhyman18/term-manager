package commands

import (
	"context"

	"go.laravel.com/console"

	"app/access"
)

type Token struct{}

func (*Token) Name() string        { return "token" }
func (*Token) Description() string { return "Print the URL that signs a browser in" }

func (*Token) Run(ctx context.Context, c *console.Console) error {
	url, err := access.LoginURL(ctx)
	if err != nil {
		return err
	}

	c.Line(url)

	return nil
}
