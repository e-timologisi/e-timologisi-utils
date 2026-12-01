package invoiceusers

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUserDiasFieldsRoundTrip(t *testing.T) {
	var user User
	raw := []byte(`{"email":"alice@example.invalid","dias_auth":{"org_code":"90001","auto_generate":true},"mellon_auth":{"linked":true}}`)
	if err := json.Unmarshal(raw, &user); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(user)
	if err != nil {
		t.Fatal(err)
	}
	var restored User
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.DiasAuth.OrgCode != "90001" || !restored.DiasAuth.AutoGenerate || !restored.MellonAuth.Linked {
		t.Fatal("user fields were lost")
	}
}

func TestLegacyUserHasNoDiasOrgCode(t *testing.T) {
	var legacy User
	if err := json.Unmarshal([]byte(`{"email":"old@example.invalid"}`), &legacy); err != nil {
		t.Fatal(err)
	}
	if legacy.DiasAuth.OrgCode != "" || legacy.DiasAuth.AutoGenerate {
		t.Fatal("old profile must have RF disabled")
	}
}

func TestDiasIncludeBanksRoundTrip(t *testing.T) {
	for raw, want := range map[string]string{
		`{"dias_auth":{"org_code":"90001","include_banks":false}}`: `"include_banks":false`,
		`{"dias_auth":{"org_code":"90001","include_banks":true}}`:  `"include_banks":true`,
	} {
		var user User
		if err := json.Unmarshal([]byte(raw), &user); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(user)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), want) {
			t.Fatalf("include_banks lost: %s", data)
		}
	}
}

func TestDiasIncludeBanksMissingStaysMissing(t *testing.T) {
	var user User
	if err := json.Unmarshal([]byte(`{"dias_auth":{"org_code":"90001"}}`), &user); err != nil {
		t.Fatal(err)
	}
	if user.DiasAuth.IncludeBanks != nil {
		t.Fatal("missing include_banks must stay nil")
	}
	data, err := json.Marshal(user)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "include_banks") {
		t.Fatalf("a profile without the field must not gain one: %s", data)
	}
}
