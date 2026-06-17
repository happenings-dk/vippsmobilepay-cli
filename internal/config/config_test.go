package config

import "testing"

func TestSaveAndLoadRoundTrip(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	f, err := Load()
	if err != nil {
		t.Fatalf("load empty: %v", err)
	}
	f.Set("prod", Profile{ClientID: "id-prod", ClientSecret: "sec-prod"})
	f.Set("sandbox", Profile{ClientID: "id-stg", ClientSecret: "sec-stg", BaseURL: "https://merchant.test.clearhaus.com", AccessToken: "tok", TokenExpiry: 123})
	f.Current = "sandbox"
	if _, err := f.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if got.CurrentName() != "sandbox" {
		t.Errorf("current = %q, want sandbox", got.CurrentName())
	}
	if p, ok := got.Get("prod"); !ok || p.ClientID != "id-prod" {
		t.Errorf("prod profile = %+v, ok=%v", p, ok)
	}
	if p, _ := got.Get("sandbox"); p.AccessToken != "tok" || p.TokenExpiry != 123 {
		t.Errorf("token not round-tripped: %+v", p)
	}
	if names := got.Names(); len(names) != 2 {
		t.Errorf("names = %v, want 2", names)
	}
}

func TestRemoveClearsCurrent(t *testing.T) {
	f := &File{Profiles: map[string]Profile{"a": {ClientID: "x"}}, Current: "a"}
	if !f.Remove("a") {
		t.Fatal("expected remove to report true")
	}
	if f.Current != "" {
		t.Errorf("current = %q, want empty after removing active profile", f.Current)
	}
	if f.Remove("missing") {
		t.Error("removing missing profile should report false")
	}
}
