package traefik_quote_follow_up

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type Config struct {
	QuoteDate   string `json:"quoteDate,omitempty"`
	ClientName  string `json:"clientName,omitempty"`
	ProjectName string `json:"projectName,omitempty"`
	Path        string `json:"path,omitempty"`
}

func CreateConfig() *Config {
	return &Config{ClientName: "there", Path: "/quote-follow-up"}
}

type QuoteFollowUp struct {
	next   http.Handler
	name   string
	config *Config
	dates  [3]string
	valid  bool
}

func New(_ context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	q := &QuoteFollowUp{next: next, name: name, config: config}
	if t, err := time.Parse("2006-01-02", config.QuoteDate); err == nil {
		q.valid = true
		for i, n := range []int{2, 5, 9} {
			q.dates[i] = t.AddDate(0, 0, n).Format("2006-01-02")
		}
	}
	if q.config.Path == "" {
		q.config.Path = "/quote-follow-up"
	}
	if q.config.ClientName == "" {
		q.config.ClientName = "there"
	}
	return q, nil
}

func (q *QuoteFollowUp) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	if !q.valid {
		q.next.ServeHTTP(rw, req)
		return
	}
	if req.URL.Path == q.config.Path {
		rw.Header().Set("Content-Type", "text/plain; charset=utf-8")
		project := ""
		if q.config.ProjectName != "" {
			project = " (" + q.config.ProjectName + ")"
		}
		fmt.Fprintf(rw, "Quote sent: %s%s\n\n", q.config.QuoteDate, project)
		fmt.Fprintf(rw, "Day 2 - %s\nHi %s, just checking the quote landed okay. Happy to adjust anything that looks off.\n\n", q.dates[0], q.config.ClientName)
		fmt.Fprintf(rw, "Day 5 - %s\nHi %s, a concrete next step: I can start with the first piece this week if that helps. Want me to hold a slot?\n\n", q.dates[1], q.config.ClientName)
		fmt.Fprintf(rw, "Day 9 - %s\nHi %s, closing the loop on the quote. If now is not right, a quick \"not now\" is fine and I will check back later.\n", q.dates[2], q.config.ClientName)
		return
	}
	rw.Header().Set("X-Follow-Up-Day-2", q.dates[0])
	rw.Header().Set("X-Follow-Up-Day-5", q.dates[1])
	rw.Header().Set("X-Follow-Up-Day-9", q.dates[2])
	q.next.ServeHTTP(rw, req)
}
