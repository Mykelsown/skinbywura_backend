package config

import "testing"

func TestValidateProductionRules(t *testing.T) {
	base := EnvData{Env: "production", DB: "postgres://x", CookieSecure: true, CookieSameSite: "lax", AllowedOrigins: []string{"https://shop.example.com"}}
	if err := base.Validate(); err != nil {
		t.Fatalf("valid production config rejected: %v", err)
	}

	bad := base
	bad.CookieSecure = false
	if bad.Validate() == nil {
		t.Fatal("insecure cookie must be rejected in production")
	}

	bad = base
	bad.AllowedOrigins = []string{"http://localhost:5173"}
	if bad.Validate() == nil {
		t.Fatal("localhost origin must be rejected in production")
	}

	bad = base
	bad.DB = ""
	if bad.Validate() == nil {
		t.Fatal("missing DATABASE_URL must be rejected")
	}
}

func TestSplitListTrimsSlashesAndBlanks(t *testing.T) {
	got := splitList(" https://a.com/ , ,https://b.com ")
	if len(got) != 2 || got[0] != "https://a.com" || got[1] != "https://b.com" {
		t.Fatalf("unexpected result: %#v", got)
	}
}

func TestValidatePaystackKey(t *testing.T) {
	base := EnvData{Env: "development", DB: "postgres://x", CookieSameSite: "lax"}
	for _, ok := range []string{"", "sk_test_abc", "sk_live_abc"} {
		c := base
		c.PaystackSecret = ok
		if err := c.Validate(); err != nil {
			t.Errorf("%q rejected: %v", ok, err)
		}
	}
	c := base
	c.PaystackSecret = "pk_live_abc"
	if c.Validate() == nil {
		t.Fatal("a public key must be rejected")
	}

	prod := EnvData{Env: "production", DB: "postgres://x", CookieSecure: true, CookieSameSite: "lax",
		AllowedOrigins: []string{"https://shop.example.com"}, PaystackSecret: "sk_live_abc", PaystackURL: "http://localhost:9999"}
	if prod.Validate() == nil {
		t.Fatal("PAYSTACK_BASE_URL must be rejected in production")
	}
}
