// Package agreement holds the rules of the local agreements register (agreements
// with Iraqi universities, ministries and institutions, twinning included).
package agreement

import (
	"strings"
	"time"
	"unicode/utf8"
)

// Agreement types.
const (
	TypeMoU      = "mou"      // مذكرة تفاهم
	TypeTwinning = "twinning" // اتفاقية توأمة
	TypeResearch = "research" // تعاون بحثي
	TypeTraining = "training" // تدريب وتطوير
	TypeServices = "services" // خدمات واستشارات
	TypeOther    = "other"
)

// Statuses as recorded; an active agreement past its end date is reported as expired.
const (
	StatusActive      = "active"
	StatusNegotiation = "negotiation"
	StatusExpired     = "expired"
)

// Partner kinds.
const (
	PartnerUniversity = "university"
	PartnerGovernment = "government"
	PartnerPrivate    = "private"
	PartnerNGO        = "ngo"
	PartnerOther      = "other"
)

// Types, Statuses and PartnerKinds list the accepted values in display order.
var (
	Types        = []string{TypeMoU, TypeTwinning, TypeResearch, TypeTraining, TypeServices, TypeOther}
	Statuses     = []string{StatusActive, StatusNegotiation, StatusExpired}
	PartnerKinds = []string{PartnerUniversity, PartnerGovernment, PartnerPrivate, PartnerNGO, PartnerOther}
)

// Limits.
const (
	maxName  = 255
	maxTitle = 300
	maxScope = 2000
	minYear  = 1950
	maxYear  = 2100
	// ExpiringDays is how far ahead an active agreement counts as "ending soon".
	ExpiringDays = 90
)

// Input is an agreement as entered; dates are YYYY-MM-DD or empty.
type Input struct {
	PartnerNameAr string `json:"partner_name_ar"`
	PartnerNameEn string `json:"partner_name_en"`
	PartnerKind   string `json:"partner_kind"`
	TitleAr       string `json:"title_ar"`
	TitleEn       string `json:"title_en"`
	Type          string `json:"type"`
	Status        string `json:"status"`
	ScopeAr       string `json:"scope_ar"`
	ScopeEn       string `json:"scope_en"`
	CollegeID     string `json:"college_id"`
	SignedAt      string `json:"signed_at"`
	ExpiresAt     string `json:"expires_at"`
}

// Normalize trims every field and defaults the status and partner kind.
func Normalize(in Input) Input {
	t := strings.TrimSpace
	out := Input{
		PartnerNameAr: t(in.PartnerNameAr), PartnerNameEn: t(in.PartnerNameEn), PartnerKind: t(in.PartnerKind),
		TitleAr: t(in.TitleAr), TitleEn: t(in.TitleEn), Type: t(in.Type), Status: t(in.Status),
		ScopeAr: t(in.ScopeAr), ScopeEn: t(in.ScopeEn), CollegeID: t(in.CollegeID),
		SignedAt: t(in.SignedAt), ExpiresAt: t(in.ExpiresAt),
	}
	if out.Status == "" {
		out.Status = StatusActive
	}
	if out.PartnerKind == "" {
		out.PartnerKind = PartnerOther
	}
	return out
}

// Validate returns one "field:code" entry per problem of a normalized input.
func Validate(in Input) []string {
	var errs []string
	text := func(field, value string, required bool, limit int) {
		switch {
		case required && value == "":
			errs = append(errs, field+":required")
		case utf8.RuneCountInString(value) > limit:
			errs = append(errs, field+":too_long")
		}
	}
	text("partner_name_ar", in.PartnerNameAr, true, maxName)
	text("partner_name_en", in.PartnerNameEn, false, maxName)
	text("title_ar", in.TitleAr, true, maxTitle)
	text("title_en", in.TitleEn, false, maxTitle)
	text("scope_ar", in.ScopeAr, false, maxScope)
	text("scope_en", in.ScopeEn, false, maxScope)
	if !contains(Types, in.Type) {
		errs = append(errs, "type:invalid")
	}
	if !contains(Statuses, in.Status) {
		errs = append(errs, "status:invalid")
	}
	if !contains(PartnerKinds, in.PartnerKind) {
		errs = append(errs, "partner_kind:invalid")
	}
	signed, okSigned := date(in.SignedAt)
	expires, okExpires := date(in.ExpiresAt)
	if !okSigned {
		errs = append(errs, "signed_at:invalid_date")
	}
	if !okExpires {
		errs = append(errs, "expires_at:invalid_date")
	}
	if in.Status == StatusActive && in.SignedAt == "" {
		errs = append(errs, "signed_at:required") // an agreement in force has been signed
	}
	if okSigned && okExpires && !signed.IsZero() && !expires.IsZero() && expires.Before(signed) {
		errs = append(errs, "expires_at:before_signed")
	}
	return errs
}

// EffectiveStatus is the status to show: an active agreement whose end date has passed is expired.
func EffectiveStatus(status string, expiresAt *time.Time, today time.Time) string {
	if status == StatusActive && expiresAt != nil && expiresAt.Before(today) {
		return StatusExpired
	}
	return status
}

// ExpiringSoon reports whether an agreement in force ends within ExpiringDays of today.
func ExpiringSoon(status string, expiresAt *time.Time, today time.Time) bool {
	if EffectiveStatus(status, expiresAt, today) != StatusActive || expiresAt == nil {
		return false
	}
	return !expiresAt.After(today.AddDate(0, 0, ExpiringDays))
}

// date parses YYYY-MM-DD; empty is a valid "no date" (zero time).
func date(v string) (time.Time, bool) {
	if v == "" {
		return time.Time{}, true
	}
	d, err := time.Parse("2006-01-02", v)
	if err != nil || d.Year() < minYear || d.Year() > maxYear {
		return time.Time{}, false
	}
	return d, true
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
