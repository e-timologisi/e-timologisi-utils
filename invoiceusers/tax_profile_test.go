package invoiceusers

import (
	"encoding/json"
	"testing"
)

func TestUserTaxProfileFieldsRoundTrip(t *testing.T) {
	var user User
	if err := json.Unmarshal([]byte(`{"email":"alice@example.invalid","business_start_date":"2024-03-15","book_category":"double"}`), &user); err != nil {
		t.Fatal(err)
	}
	if user.BusinessStartDate != "2024-03-15" || user.BookCategory != "double" {
		t.Fatal("tax profile fields were not read")
	}
	data, err := json.Marshal(user)
	if err != nil {
		t.Fatal(err)
	}
	var restored User
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.BusinessStartDate != "2024-03-15" || restored.BookCategory != "double" {
		t.Fatal("tax profile fields were lost")
	}

	var legacy User
	if err := json.Unmarshal([]byte(`{"email":"old@example.invalid"}`), &legacy); err != nil {
		t.Fatal(err)
	}
	if legacy.BusinessStartDate != "" || legacy.BookCategory != "" {
		t.Fatal("old profile should have no start date or book category")
	}
}
