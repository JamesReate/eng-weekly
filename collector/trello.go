package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// Normalized output shapes — raw facts only, no summarizing.

type trelloOutput struct {
	Range  dateRange     `json:"collected_range"`
	Boards []trelloBoard `json:"boards"`
}

type dateRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

type trelloBoard struct {
	ID        string       `json:"id"`
	Name      string       `json:"name"`
	ThemeHint string       `json:"theme_hint,omitempty"`
	Cards     []trelloCard `json:"cards"`
}

type trelloCard struct {
	Title        string   `json:"title"`
	Role         string   `json:"role"` // blocked | in_progress | review | up_next | done | …
	List         string   `json:"list"`
	Members      []string `json:"members,omitempty"`
	Labels       []string `json:"labels,omitempty"`
	Due          string   `json:"due,omitempty"`
	LastActivity string   `json:"last_activity"`
	URL          string   `json:"url"`
}

// Trello API response shapes (only the fields we read).

type apiList struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type apiMember struct {
	ID       string `json:"id"`
	FullName string `json:"fullName"`
	Username string `json:"username"`
}

type apiCard struct {
	Name             string    `json:"name"`
	IDList           string    `json:"idList"`
	IDMembers        []string  `json:"idMembers"`
	Labels           []apiList `json:"labels"` // reuses ID/Name shape
	Due              *string   `json:"due"`
	DateLastActivity time.Time `json:"dateLastActivity"`
	ShortURL         string    `json:"shortUrl"`
}

func collectTrello(s *Settings, env map[string]string, opts options, outDir string) error {
	key, token := env["TRELLO_API_KEY"], env["TRELLO_TOKEN"]
	if key == "" || token == "" {
		return fmt.Errorf("TRELLO_API_KEY / TRELLO_TOKEN missing from .env")
	}
	if len(s.Trello.Boards) == 0 {
		return fmt.Errorf("no trello.boards configured in settings.yaml")
	}

	// Invert the role mapping: list name -> role.
	roleOf := map[string]string{}
	for role, names := range s.Trello.Lists {
		for _, n := range names {
			roleOf[n] = role
		}
	}

	client := &trelloClient{key: key, token: token, http: &http.Client{Timeout: 30 * time.Second}}
	cutoff := opts.End.AddDate(0, 0, -s.Trello.ActivityWindowDays)

	out := trelloOutput{Range: dateRange{opts.Start.Format("2006-01-02"), opts.End.Format("2006-01-02")}}
	for _, b := range s.Trello.Boards {
		var lists []apiList
		if err := client.get("/boards/"+b.ID+"/lists", url.Values{"fields": {"name"}}, &lists); err != nil {
			return fmt.Errorf("board %s lists: %w", b.ID, err)
		}
		var members []apiMember
		if err := client.get("/boards/"+b.ID+"/members", url.Values{"fields": {"fullName,username"}}, &members); err != nil {
			return fmt.Errorf("board %s members: %w", b.ID, err)
		}
		var cards []apiCard
		fields := url.Values{"fields": {"name,idList,idMembers,labels,due,dateLastActivity,shortUrl"}}
		if err := client.get("/boards/"+b.ID+"/cards", fields, &cards); err != nil {
			return fmt.Errorf("board %s cards: %w", b.ID, err)
		}

		listName := map[string]string{}
		for _, l := range lists {
			listName[l.ID] = l.Name
		}
		memberName := map[string]string{}
		for _, m := range members {
			name := m.FullName
			if name == "" {
				name = m.Username
			}
			memberName[m.ID] = name
		}

		board := trelloBoard{ID: b.ID, Name: b.Name, ThemeHint: b.ThemeHint, Cards: []trelloCard{}}
		for _, c := range cards {
			role, mapped := roleOf[listName[c.IDList]]
			if !mapped {
				continue // Resources, Icebox, Junk Drawer, …
			}
			if c.DateLastActivity.Before(cutoff) {
				continue // stale
			}
			// "Done" only counts as done if it happened this week; older
			// done cards are history, not news. (dateLastActivity is a proxy
			// for the move date — good enough without the actions API.)
			if role == "done" && c.DateLastActivity.Before(opts.Start) {
				continue
			}
			card := trelloCard{
				Title:        c.Name,
				Role:         role,
				List:         listName[c.IDList],
				LastActivity: c.DateLastActivity.Format("2006-01-02"),
				URL:          c.ShortURL,
			}
			for _, id := range c.IDMembers {
				if n := memberName[id]; n != "" {
					card.Members = append(card.Members, n)
				}
			}
			for _, l := range c.Labels {
				if l.Name != "" {
					card.Labels = append(card.Labels, l.Name)
				}
			}
			if c.Due != nil {
				card.Due = (*c.Due)[:10]
			}
			board.Cards = append(board.Cards, card)
		}
		out.Boards = append(out.Boards, board)
		fmt.Printf("  Trello: %-40q %d cards\n", b.Name, len(board.Cards))
	}

	path := filepath.Join(outDir, "trello.json")
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

type trelloClient struct {
	key, token string
	http       *http.Client
}

func (c *trelloClient) get(path string, q url.Values, into any) error {
	q.Set("key", c.key)
	q.Set("token", c.token)
	resp, err := c.http.Get("https://api.trello.com/1" + path + "?" + q.Encode())
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", path, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(into)
}
