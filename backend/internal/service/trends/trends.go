// Package trends turns the university's OpenAlex works into research trends: every
// topic's publications in the last two years against the two years before, grouped by
// field, with the works behind each number. Names are OpenAlex's own (English).
package trends

import (
	"sort"
	"strings"
	"time"

	"github.com/haydary1986/turath-research/backend/internal/apiclient"
)

// Directions of a topic.
const (
	Rising    = "rising"
	Declining = "declining"
	Stable    = "stable"
	New       = "new" // no works in the previous period
)

// Window is the number of years in each compared period.
const Window = 2

// Work is one publication behind a topic.
type Work struct {
	Title     string   `json:"title"`
	Year      int      `json:"year"`
	Venue     string   `json:"venue,omitempty"`
	Citations int      `json:"citations"`
	URL       string   `json:"url"`
	OpenAlex  string   `json:"openalex"`
	Authors   []string `json:"authors"` // the university's authors on the work
}

// Topic is one OpenAlex topic with its counts in both periods.
type Topic struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Subfield  string `json:"subfield"`
	Field     string `json:"field"`
	Recent    int    `json:"recent"`
	Previous  int    `json:"previous"`
	Delta     int    `json:"delta"`
	Direction string `json:"direction"`
	Citations int    `json:"citations"`
	Works     []Work `json:"works,omitempty"`
}

// Field sums the topics of one OpenAlex field.
type Field struct {
	Name     string `json:"name"`
	Recent   int    `json:"recent"`
	Previous int    `json:"previous"`
	Topics   int    `json:"topics"`
}

// Snapshot is one computed trends view.
type Snapshot struct {
	GeneratedAt time.Time `json:"generated_at"`
	RecentFrom  int       `json:"recent_from"`
	RecentTo    int       `json:"recent_to"`
	PrevFrom    int       `json:"previous_from"`
	PrevTo      int       `json:"previous_to"`
	Works       int       `json:"works"`
	Fields      []Field   `json:"fields"`
	Topics      []Topic   `json:"topics"`
}

// Periods returns the compared year ranges for the current year: the last Window years
// (the current one included) and the Window years before them.
func Periods(currentYear int) (recentFrom, recentTo, prevFrom, prevTo int) {
	recentTo, recentFrom = currentYear, currentYear-Window+1
	return recentFrom, recentTo, recentFrom - Window, recentFrom - 1
}

// TopicKey is the short OpenAlex id of a topic ("T10234").
func TopicKey(id string) string {
	return id[strings.LastIndex(id, "/")+1:]
}

func direction(recent, previous int) string {
	switch {
	case previous == 0 && recent > 0:
		return New
	case recent > previous:
		return Rising
	case recent < previous:
		return Declining
	default:
		return Stable
	}
}

// Build computes the snapshot from the institution's works. Works without a topic, or
// outside both periods, are not counted.
func Build(works []apiclient.OpenAlexTopicWork, ror string, now time.Time) Snapshot {
	recentFrom, recentTo, prevFrom, prevTo := Periods(now.Year())
	snap := Snapshot{GeneratedAt: now, RecentFrom: recentFrom, RecentTo: recentTo, PrevFrom: prevFrom, PrevTo: prevTo}
	topics := map[string]*Topic{}
	rorURL := "https://ror.org/" + ror
	for _, w := range works {
		if w.PrimaryTopic == nil || w.PublicationYear < prevFrom || w.PublicationYear > recentTo {
			continue
		}
		key := TopicKey(w.PrimaryTopic.ID)
		t := topics[key]
		if t == nil {
			t = &Topic{ID: key, Name: w.PrimaryTopic.DisplayName, Subfield: w.PrimaryTopic.Subfield.DisplayName,
				Field: w.PrimaryTopic.Field.DisplayName}
			topics[key] = t
		}
		if w.PublicationYear >= recentFrom {
			t.Recent++
		} else {
			t.Previous++
		}
		t.Citations += w.CitedByCount
		t.Works = append(t.Works, toWork(w, rorURL))
		snap.Works++
	}

	fields := map[string]*Field{}
	for _, t := range topics {
		t.Delta, t.Direction = t.Recent-t.Previous, direction(t.Recent, t.Previous)
		sort.SliceStable(t.Works, func(i, j int) bool {
			if t.Works[i].Year != t.Works[j].Year {
				return t.Works[i].Year > t.Works[j].Year
			}
			return t.Works[i].Citations > t.Works[j].Citations
		})
		snap.Topics = append(snap.Topics, *t)
		f := fields[t.Field]
		if f == nil {
			f = &Field{Name: t.Field}
			fields[t.Field] = f
		}
		f.Recent += t.Recent
		f.Previous += t.Previous
		f.Topics++
	}
	// Biggest change first, then the most active topics.
	sort.Slice(snap.Topics, func(i, j int) bool {
		a, b := snap.Topics[i], snap.Topics[j]
		if a.Delta != b.Delta {
			return a.Delta > b.Delta
		}
		if a.Recent != b.Recent {
			return a.Recent > b.Recent
		}
		return a.Name < b.Name
	})
	for _, f := range fields {
		snap.Fields = append(snap.Fields, *f)
	}
	sort.Slice(snap.Fields, func(i, j int) bool {
		if snap.Fields[i].Recent != snap.Fields[j].Recent {
			return snap.Fields[i].Recent > snap.Fields[j].Recent
		}
		return snap.Fields[i].Name < snap.Fields[j].Name
	})
	return snap
}

func toWork(w apiclient.OpenAlexTopicWork, rorURL string) Work {
	work := Work{Title: w.DisplayName, Year: w.PublicationYear, Citations: w.CitedByCount, OpenAlex: w.ID}
	switch {
	case w.DOI != "":
		work.URL = w.DOI
	case w.PrimaryLocation != nil && w.PrimaryLocation.LandingPageURL != "":
		work.URL = w.PrimaryLocation.LandingPageURL
	default:
		work.URL = w.ID
	}
	if w.PrimaryLocation != nil && w.PrimaryLocation.Source != nil {
		work.Venue = w.PrimaryLocation.Source.DisplayName
	}
	for _, a := range w.Authorships {
		for _, inst := range a.Institutions {
			if strings.EqualFold(inst.ROR, rorURL) {
				work.Authors = append(work.Authors, a.Author.DisplayName)
				break
			}
		}
	}
	return work
}

// WithoutWorks is the snapshot's list view: topics without their work lists.
func (s Snapshot) WithoutWorks() Snapshot {
	out := s
	out.Topics = make([]Topic, len(s.Topics))
	for i, t := range s.Topics {
		t.Works = nil
		out.Topics[i] = t
	}
	return out
}

// Find returns one topic by its short id.
func (s Snapshot) Find(id string) (Topic, bool) {
	for _, t := range s.Topics {
		if t.ID == id {
			return t, true
		}
	}
	return Topic{}, false
}
