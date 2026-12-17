package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.SignedIn(t)

	client.Get(tests.URL("/")).AssertOK().AssertInertia("Welcome").AssertProp("laravelVersion", laravel.Version)
}
