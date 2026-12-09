package main

import "testing"

func TestRequireEnv(t *testing.T) {
	t.Setenv("TEST_REQUIRE_ENV", "value")
	if got, err := requireEnv("TEST_REQUIRE_ENV"); err != nil || got != "value" {
		t.Fatalf("got %q, %v; want \"value\", nil", got, err)
	}

	t.Setenv("TEST_REQUIRE_ENV", "")
	if _, err := requireEnv("TEST_REQUIRE_ENV"); err == nil {
		t.Fatal("want error for empty value")
	}
}
