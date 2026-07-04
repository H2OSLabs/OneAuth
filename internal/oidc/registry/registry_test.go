package registry

import (
	"context"
	"net/http"
	"testing"
)

// stubTestAdapter satisfies CustomAdapter for tests; no real behavior.
type stubTestAdapter struct{ t string }

func (s *stubTestAdapter) Type() string                                                          { return s.t }
func (*stubTestAdapter) RenderKratosConfig(Provider) (string, error)                             { return "", nil }
func (*stubTestAdapter) SyncHydraClient(context.Context, HydraAdminClient, Provider) error       { return nil }
func (*stubTestAdapter) RegisterRoutes(*http.ServeMux, Deps)                                     {}

func TestRegister_DuplicateTypePanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on duplicate registration")
		}
	}()
	// Use GroupCustom so the test entry doesn't pollute Native count assertions
	// in TestList / TestNativeCount_AllTwentySixRegistered.
	Register(TypeMeta{Type: "_dup_test", Group: GroupCustom, Adapter: &stubTestAdapter{t: "_dup_test"}, Fields: minimalFields()})
	Register(TypeMeta{Type: "_dup_test", Group: GroupCustom, Adapter: &stubTestAdapter{t: "_dup_test"}, Fields: minimalFields()})
}

func TestGet_ReturnsRegisteredEntry(t *testing.T) {
	tm, ok := Get("google")
	if !ok {
		t.Fatal("expected google to be registered")
	}
	if tm.Type != "google" || tm.Group != GroupNative {
		t.Fatalf("unexpected meta: %+v", tm)
	}
}

func TestGet_UnknownReturnsFalse(t *testing.T) {
	if _, ok := Get("does-not-exist"); ok {
		t.Fatal("expected ok=false for unknown type")
	}
}

func TestList_GroupsAndOrder(t *testing.T) {
	all := List()
	if len(all.Native) < 5 {
		t.Fatalf("expected ≥5 native entries, got %d", len(all.Native))
	}
	// Native list is alphabetically sorted by Type.
	for i := 1; i < len(all.Native); i++ {
		if all.Native[i-1].Type > all.Native[i].Type {
			t.Fatalf("native list not sorted: %s before %s", all.Native[i-1].Type, all.Native[i].Type)
		}
	}
}

func TestFieldSpec_HasUniversals(t *testing.T) {
	tm, _ := Get("google")
	hasClientID, hasSecret := false, false
	for _, f := range tm.Fields {
		if f.Name == "client_id" {
			hasClientID = true
		}
		if f.Name == "client_secret" && f.Sensitive {
			hasSecret = true
		}
	}
	if !hasClientID || !hasSecret {
		t.Fatalf("google missing universal fields: client_id=%v secret(sensitive)=%v", hasClientID, hasSecret)
	}
}

// minimalFields returns the universal client_id + client_secret pair used by
// most natives, suitable as a placeholder in the duplicate-registration test.
func minimalFields() []FieldSpec {
	return []FieldSpec{
		{Name: "client_id", Type: "string", Required: true},
		{Name: "client_secret", Type: "secret", Required: true, Sensitive: true},
	}
}

func TestNativeCount_AllTwentySixRegistered(t *testing.T) {
	all := List()
	if len(all.Native) != 26 {
		t.Fatalf("expected 26 native providers (full Kratos v25.4.0 set), got %d", len(all.Native))
	}
}
