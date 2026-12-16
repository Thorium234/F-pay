package notifications

import (
	"strings"
	"testing"
)

func TestNormalizePhone(t *testing.T) {
	valid := []string{"+254700000000", " +254712345678 "}
	for _, raw := range valid {
		got, err := NormalizePhone(raw)
		if err != nil {
			t.Fatalf("NormalizePhone(%q) returned error: %v", raw, err)
		}
		if got != strings.TrimSpace(raw) {
			t.Fatalf("NormalizePhone(%q) = %q", raw, got)
		}
	}
	invalid := []string{"", "0700000000", "254700000000", "+0123456789", "+25470abc", "+2547 000 000", "+1234567", "+1234567890123456"}
	for _, raw := range invalid {
		if _, err := NormalizePhone(raw); err == nil {
			t.Fatalf("NormalizePhone(%q) should fail", raw)
		}
	}
}

func TestMaskPhone(t *testing.T) {
	cases := map[string]string{
		"+254700000000": "+2547******00",
		"+254712345678": "+2547******78",
		"12345678":      "12345*78",
		"1234567":       "*******",
	}
	for in, want := range cases {
		if got := MaskPhone(in); got != want {
			t.Fatalf("MaskPhone(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValidateTemplateCode(t *testing.T) {
	for _, ok := range []string{"PAYMENT_COMPLETED", "AB", "REGISTRATION_SUCCESS_2"} {
		if err := ValidateTemplateCode(ok); err != nil {
			t.Fatalf("ValidateTemplateCode(%q) unexpected error: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "A", "lowercase", "1STARTS_WITH_DIGIT", "HAS SPACE", "DASH-CODE", strings.Repeat("A", 101)} {
		if err := ValidateTemplateCode(bad); err == nil {
			t.Fatalf("ValidateTemplateCode(%q) should fail", bad)
		}
	}
}

func TestValidateTemplateMessage(t *testing.T) {
	for _, ok := range []string{"Hello", "Payment of {{amount}} completed for {{ farmer_name }}", "No placeholders here."} {
		if err := ValidateTemplateMessage(ok); err != nil {
			t.Fatalf("ValidateTemplateMessage(%q) unexpected error: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "   ", "Hello {{amount", "Hello amount}}", "Hello {{1bad}}", "Hello {{bad name}}", strings.Repeat("a", 1001)} {
		if err := ValidateTemplateMessage(bad); err == nil {
			t.Fatalf("ValidateTemplateMessage(%q) should fail", bad)
		}
	}
}

func TestRenderTemplate(t *testing.T) {
	msg := "F-Pay: Payment of {{amount}} completed. Ref {{ reference }}."
	got, err := RenderTemplate(msg, map[string]string{"amount": "KES 47,000", "reference": "PAY-2026-001"})
	if err != nil {
		t.Fatalf("RenderTemplate error: %v", err)
	}
	want := "F-Pay: Payment of KES 47,000 completed. Ref PAY-2026-001."
	if got != want {
		t.Fatalf("RenderTemplate = %q, want %q", got, want)
	}

	vars := TemplateVariables(msg)
	if len(vars) != 2 || vars[0] != "amount" || vars[1] != "reference" {
		t.Fatalf("TemplateVariables = %v", vars)
	}

	_, err = RenderTemplate(msg, map[string]string{"amount": "KES 47,000"})
	if err == nil {
		t.Fatal("RenderTemplate should fail when a variable is missing")
	}
	if !strings.Contains(err.Error(), "reference") {
		t.Fatalf("missing variable error should name the variable: %v", err)
	}

	if _, err := RenderTemplate("{{big}}", map[string]string{"big": strings.Repeat("x", 1001)}); err == nil {
		t.Fatal("RenderTemplate should reject messages over 1000 characters")
	}
}
