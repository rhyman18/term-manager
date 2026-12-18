package main

import "testing"

func TestCommandMatchesTheFrameworksParsing(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, "serve"},
		{[]string{"token"}, "token"},
		{[]string{"-q", "token"}, "token"},
		{[]string{"--quiet", "token"}, "token"},
		{[]string{"-vv", "migrate:status"}, "migrate:status"},
		{[]string{"-n", "migrate", "--force"}, "migrate"},
		{[]string{"-help"}, "help"},
		{[]string{"-h"}, "help"},
		{[]string{"serve", "--help"}, "help"},
		{[]string{"token", "-h"}, "help"},
		{[]string{"--port=8080"}, "serve"},
		{[]string{"--port", "8080"}, "serve"},
	} {
		if got := command(c.args); got != c.want {
			t.Errorf("command(%q) = %q, want %q", c.args, got, c.want)
		}
	}
}
