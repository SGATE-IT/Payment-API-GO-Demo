package config

import "testing"

func TestAPIHostHasNoPath(t *testing.T) {
	if APIHost != "https://api-dev.gccpay.cn" {
		t.Fatalf("APIHost = %q, want %q", APIHost, "https://api-dev.gccpay.cn")
	}
}
