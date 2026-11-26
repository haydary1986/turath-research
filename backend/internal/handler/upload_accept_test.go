package handler

import "testing"

func TestUploadAccept(t *testing.T) {
	cases := []struct {
		accept uploadAccept
		mime   string
		want   bool
	}{
		{acceptPDF, "application/pdf", true},
		{acceptPDF, "image/png", false},
		{acceptPDF, "image/jpeg", false},
		{acceptImage, "image/png", true},
		{acceptImage, "application/pdf", false},
		{acceptAny, "image/jpeg", true},
		{acceptAny, "application/pdf", true},
	}
	for _, c := range cases {
		if got := c.accept.allows(c.mime); got != c.want {
			t.Errorf("accept %d allows(%s) = %v, want %v", c.accept, c.mime, got, c.want)
		}
	}
}
