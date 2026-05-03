package cli

import "testing"

func TestNormalizeAuthSubs(t *testing.T) {
	subs := map[string]string{
		"token":      "mint_token",
		"setup":      "setup_wizard",
		"ensure":     "ensure_setup",
		"verify":     "verify",
		"start_over": "start_over",
	}
	for sub, want := range subs {
		got, err := NormalizeAction("auth", sub)
		if err != nil {
			t.Fatalf("NormalizeAction(auth, %s): %v", sub, err)
		}
		if got != want {
			t.Errorf("NormalizeAction(auth, %s) = %q, want %q", sub, got, want)
		}
	}
}

func TestNormalizeVerifySubs(t *testing.T) {
	subs := map[string]string{
		"adapter": "verify",
		"auth":    "verify_auth",
		"git":     "verify_git",
		"repo":    "verify_repo",
		"label":   "verify_label",
		"all":     "verify_all",
	}
	for sub, want := range subs {
		got, err := NormalizeAction("verify", sub)
		if err != nil {
			t.Fatalf("NormalizeAction(verify, %s): %v", sub, err)
		}
		if got != want {
			t.Errorf("NormalizeAction(verify, %s) = %q, want %q", sub, got, want)
		}
	}
}

func TestNormalizeUnknownSub(t *testing.T) {
	_, err := NormalizeAction("auth", "bogus")
	if err == nil {
		t.Fatal("expected error for unknown sub")
	}
	fe, ok := err.(*FatalError)
	if !ok {
		t.Fatalf("expected FatalError, got %T", err)
	}
	if fe.Code != FatalUnsupported {
		t.Errorf("code = %q, want %q", fe.Code, FatalUnsupported)
	}
}

func TestNormalizeUnknownDomain(t *testing.T) {
	_, err := NormalizeAction("unknown", "anything")
	if err == nil {
		t.Fatal("expected error for unknown domain")
	}
	fe, ok := err.(*FatalError)
	if !ok {
		t.Fatalf("expected FatalError, got %T", err)
	}
	if fe.Code != FatalUnsupported {
		t.Errorf("code = %q, want %q", fe.Code, FatalUnsupported)
	}
}
