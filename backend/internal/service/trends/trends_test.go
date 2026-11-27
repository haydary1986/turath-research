package trends

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/haydary1986/turath-research/backend/internal/apiclient"
)

func work(t *testing.T, raw string) apiclient.OpenAlexTopicWork {
	t.Helper()
	var w apiclient.OpenAlexTopicWork
	if err := json.Unmarshal([]byte(raw), &w); err != nil {
		t.Fatal(err)
	}
	return w
}

const mxene = `"primary_topic":{"id":"https://openalex.org/T1","display_name":"MXene Materials","subfield":{"display_name":"Materials Chemistry"},"field":{"display_name":"Materials Science"}}`
const iot = `"primary_topic":{"id":"https://openalex.org/T2","display_name":"IoT Computing","subfield":{"display_name":"Networks"},"field":{"display_name":"Computer Science"}}`

func TestBuild(t *testing.T) {
	now := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
	works := []apiclient.OpenAlexTopicWork{
		work(t, `{"id":"https://openalex.org/W1","doi":"https://doi.org/10.1/a","display_name":"A","publication_year":2026,"cited_by_count":3,`+mxene+`,
			"primary_location":{"source":{"display_name":"J Mat"}},
			"authorships":[{"author":{"display_name":"Ali"},"institutions":[{"ror":"https://ror.org/019vd4365"}]},{"author":{"display_name":"Other"},"institutions":[{"ror":"https://ror.org/x"}]}]}`),
		work(t, `{"id":"https://openalex.org/W2","display_name":"B","publication_year":2025,"cited_by_count":1,`+mxene+`,"primary_location":{"landing_page_url":"https://j.example/b"}}`),
		work(t, `{"id":"https://openalex.org/W3","display_name":"C","publication_year":2024,`+iot+`}`),
		work(t, `{"id":"https://openalex.org/W4","display_name":"D","publication_year":2023,`+iot+`}`),
		work(t, `{"id":"https://openalex.org/W5","display_name":"E","publication_year":2025,`+iot+`}`),
		work(t, `{"id":"https://openalex.org/W6","display_name":"Old","publication_year":2019,`+iot+`}`),
		work(t, `{"id":"https://openalex.org/W7","display_name":"No topic","publication_year":2026}`),
	}
	s := Build(works, "019vd4365", now)
	if s.RecentFrom != 2025 || s.RecentTo != 2026 || s.PrevFrom != 2023 || s.PrevTo != 2024 || s.Works != 5 {
		t.Fatalf("periods/works = %+v", s)
	}
	if len(s.Topics) != 2 || s.Topics[0].ID != "T1" {
		t.Fatalf("topics = %+v", s.Topics)
	}
	mx, iotT := s.Topics[0], s.Topics[1]
	if mx.Recent != 2 || mx.Previous != 0 || mx.Direction != New || mx.Name != "MXene Materials" {
		t.Errorf("mxene = %+v", mx)
	}
	if iotT.Recent != 1 || iotT.Previous != 2 || iotT.Direction != Declining || iotT.Delta != -1 {
		t.Errorf("iot = %+v", iotT)
	}
	w := mx.Works[0]
	if w.Title != "A" || w.URL != "https://doi.org/10.1/a" || w.Venue != "J Mat" || len(w.Authors) != 1 || w.Authors[0] != "Ali" {
		t.Errorf("first work = %+v", w)
	}
	if mx.Works[1].URL != "https://j.example/b" {
		t.Errorf("landing page fallback = %+v", mx.Works[1])
	}
	if len(s.Fields) != 2 || s.Fields[0].Name != "Materials Science" {
		t.Errorf("fields = %+v", s.Fields)
	}
	if found, ok := s.Find("T2"); !ok || found.Name != "IoT Computing" {
		t.Errorf("find = %+v %v", found, ok)
	}
	if list := s.WithoutWorks(); list.Topics[0].Works != nil || s.Topics[0].Works == nil {
		t.Error("list view must drop works without touching the snapshot")
	}
}

func TestDirection(t *testing.T) {
	cases := map[[2]int]string{{3, 1}: Rising, {1, 3}: Declining, {2, 2}: Stable, {4, 0}: New}
	for in, want := range cases {
		if got := direction(in[0], in[1]); got != want {
			t.Errorf("direction(%v) = %s, want %s", in, got, want)
		}
	}
}
