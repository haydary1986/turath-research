package agreement

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func valid() Input {
	return Normalize(Input{PartnerNameAr: " جامعة بغداد ", TitleAr: "اتفاقية توأمة", Type: TypeTwinning, SignedAt: "2026-01-10", ExpiresAt: "2029-01-10"})
}

func TestNormalizeDefaults(t *testing.T) {
	in := valid()
	if in.PartnerNameAr != "جامعة بغداد" || in.Status != StatusActive || in.PartnerKind != PartnerOther {
		t.Fatalf("normalize = %+v", in)
	}
	if errs := Validate(in); len(errs) != 0 {
		t.Fatalf("valid agreement rejected: %v", errs)
	}
}

func TestValidate(t *testing.T) {
	cases := map[string]func(*Input){
		"partner_name_ar:required": func(i *Input) { i.PartnerNameAr = "" },
		"title_ar:too_long":        func(i *Input) { i.TitleAr = strings.Repeat("ع", maxTitle+1) },
		"type:invalid":             func(i *Input) { i.Type = "marriage" },
		"status:invalid":           func(i *Input) { i.Status = "deleted" },
		"partner_kind:invalid":     func(i *Input) { i.PartnerKind = "alien" },
		"signed_at:invalid_date":   func(i *Input) { i.SignedAt = "10/01/2026" },
		"expires_at:before_signed": func(i *Input) { i.ExpiresAt = "2025-12-31" },
		"signed_at:required":       func(i *Input) { i.SignedAt = ""; i.ExpiresAt = "" },
	}
	for want, mutate := range cases {
		in := valid()
		mutate(&in)
		if errs := Validate(in); !slices.Contains(errs, want) {
			t.Errorf("want %s, got %v", want, errs)
		}
	}
	negotiating := valid()
	negotiating.Status, negotiating.SignedAt, negotiating.ExpiresAt = StatusNegotiation, "", ""
	if errs := Validate(negotiating); len(errs) != 0 {
		t.Errorf("an agreement under negotiation needs no dates: %v", errs)
	}
}

func TestEffectiveStatusAndExpiring(t *testing.T) {
	today := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)
	past := today.AddDate(0, 0, -1)
	soon := today.AddDate(0, 0, 30)
	later := today.AddDate(1, 0, 0)
	if EffectiveStatus(StatusActive, &past, today) != StatusExpired {
		t.Error("an active agreement past its end is expired")
	}
	if EffectiveStatus(StatusNegotiation, &past, today) != StatusNegotiation {
		t.Error("only active agreements expire by date")
	}
	if !ExpiringSoon(StatusActive, &soon, today) || ExpiringSoon(StatusActive, &later, today) || ExpiringSoon(StatusActive, &past, today) {
		t.Error("expiring window wrong")
	}
	if ExpiringSoon(StatusActive, nil, today) {
		t.Error("an open-ended agreement never expires")
	}
}
