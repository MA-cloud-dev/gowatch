package netguard

import "testing"

func TestValidateHTTPURLRejectsPrivateAddresses(t *testing.T) {
	for _, raw := range []string{
		"http://127.0.0.1:8080",
		"http://localhost:8080",
		"http://10.1.2.3",
		"http://172.16.0.1",
		"http://192.168.1.10",
		"http://169.254.169.254",
		"http://[::1]:8080",
	} {
		if err := ValidateHTTPURL(raw); err == nil {
			t.Fatalf("%s was allowed, want rejection", raw)
		}
	}
}

func TestValidateHTTPURLAllowsPublicAddress(t *testing.T) {
	if err := ValidateHTTPURL("http://8.8.8.8/healthz"); err != nil {
		t.Fatalf("public address rejected: %v", err)
	}
}
