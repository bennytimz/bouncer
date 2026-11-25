// Package census scans the most active realms on a network and reports
// aggregate numbers only (CLAUDE.md §14).
//
// Activity is the number of successful transactions that call a realm
// (MsgCall) in a block window, read from a tx-indexer's GraphQL API. A
// transaction calling the same realm twice counts once. MsgRun scripts are
// not attributed to the realms they import.
//
// Responsible disclosure: Summary names no realm. Per-realm results exist
// only in Private, which the CLI writes to a file the caller chooses and
// which must never be committed or published: findings on a specific
// mainnet realm go to its author privately.
package census

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/bennytimz/bouncer/internal/report"
	"github.com/bennytimz/bouncer/internal/rules"
	"github.com/bennytimz/bouncer/internal/score"
)

// Activity is one realm's activity in the window.
type Activity struct {
	Path    string `json:"path"`
	Txs     int    `json:"txs"`
	Callers int    `json:"callers"`
}

// Indexer reads transactions from a tx-indexer's GraphQL endpoint.
type Indexer struct {
	URL  string
	HTTP *http.Client
	// PageSize is the number of transactions per query (default 5000).
	PageSize int
}

type gqlTx struct {
	Height   int64 `json:"block_height"`
	Messages []struct {
		Value struct {
			Type    string `json:"__typename"`
			Caller  string `json:"caller"`
			PkgPath string `json:"pkg_path"`
		} `json:"value"`
	} `json:"messages"`
}

// query runs one GraphQL query and decodes data into out.
func (ix Indexer) query(ctx context.Context, q string, out any) error {
	body, _ := json.Marshal(map[string]string{"query": q})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ix.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	hc := ix.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 2 * time.Minute}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return fmt.Errorf("indexer: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	var env struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		return fmt.Errorf("indexer: %w", err)
	}
	if len(env.Errors) > 0 {
		return fmt.Errorf("indexer: %s", env.Errors[0].Message)
	}
	return json.Unmarshal(env.Data, out)
}

// LatestHeight returns the indexer's latest block height.
func (ix Indexer) LatestHeight(ctx context.Context) (int64, error) {
	var out struct {
		H int64 `json:"latestBlockHeight"`
	}
	err := ix.query(ctx, "{ latestBlockHeight }", &out)
	return out.H, err
}

// BlockTime returns the time of block height.
func (ix Indexer) BlockTime(ctx context.Context, height int64) (time.Time, error) {
	var out struct {
		Blocks []struct {
			Time time.Time `json:"time"`
		} `json:"getBlocks"`
	}
	q := fmt.Sprintf("{ getBlocks(where: {height: {eq: %d}}, limit: 1) { time } }", height)
	if err := ix.query(ctx, q, &out); err != nil {
		return time.Time{}, err
	}
	if len(out.Blocks) == 0 {
		return time.Time{}, fmt.Errorf("indexer: no block %d", height)
	}
	return out.Blocks[0].Time, nil
}

// Activity counts successful MsgCall transactions per realm in blocks
// (from, to], realms only (gno.land/r/...).
func (ix Indexer) Activity(ctx context.Context, from, to int64) ([]Activity, error) {
	size := ix.PageSize
	if size <= 0 {
		size = 5000
	}
	txs := map[string]int{}
	callers := map[string]map[string]bool{}
	after := from
	for after < to {
		q := fmt.Sprintf(`{ getTransactions(where: {success: {eq: true}, block_height: {gt: %d, lt: %d}}, order: {heightAndIndex: ASC}, limit: %d) { block_height messages { value { __typename ... on MsgCall { caller pkg_path } } } } }`, after, to+1, size)
		var out struct {
			Txs []gqlTx `json:"getTransactions"`
		}
		if err := ix.query(ctx, q, &out); err != nil {
			return nil, err
		}
		page := out.Txs
		if len(page) == 0 {
			break
		}
		next := page[len(page)-1].Height
		if len(page) == size {
			// The last height may continue in the next page: drop it here
			// and read it again from the start.
			last := next
			for len(page) > 0 && page[len(page)-1].Height == last {
				page = page[:len(page)-1]
			}
			if len(page) == 0 {
				return nil, fmt.Errorf("indexer: more than %d transactions in block %d; raise the page size", size, last)
			}
			next = last - 1
		}
		for _, tx := range page {
			seen := map[string]bool{}
			for _, m := range tx.Messages {
				v := m.Value
				if v.Type != "MsgCall" || !strings.HasPrefix(v.PkgPath, "gno.land/r/") {
					continue
				}
				if !seen[v.PkgPath] {
					seen[v.PkgPath] = true
					txs[v.PkgPath]++
				}
				if callers[v.PkgPath] == nil {
					callers[v.PkgPath] = map[string]bool{}
				}
				callers[v.PkgPath][v.Caller] = true
			}
		}
		after = next
	}
	out := make([]Activity, 0, len(txs))
	for p, n := range txs {
		out = append(out, Activity{Path: p, Txs: n, Callers: len(callers[p])})
	}
	SortActivity(out)
	return out, nil
}

// SortActivity orders by transactions, then distinct callers, both
// descending, then path.
func SortActivity(as []Activity) {
	sort.Slice(as, func(i, j int) bool {
		a, b := as[i], as[j]
		if a.Txs != b.Txs {
			return a.Txs > b.Txs
		}
		if a.Callers != b.Callers {
			return a.Callers > b.Callers
		}
		return a.Path < b.Path
	})
}

// Result is one realm's census result. It names the realm: private.
type Result struct {
	Activity
	Scanned  bool                   `json:"scanned"`
	Error    string                 `json:"error,omitempty"`
	Files    int                    `json:"files"`
	Findings []report.ProvedFinding `json:"findings"`
	Score    int                    `json:"score"`
	Grade    string                 `json:"grade"`
	Verdict  string                 `json:"verdict"`
}

// Rate fills r's score, grade and verdict from its findings. Dependencies
// are not counted: the census has no registry statuses for them.
func (r *Result) Rate() {
	fs := make([]score.Finding, len(r.Findings))
	for i, f := range r.Findings {
		fs[i] = score.Finding{Severity: f.Severity, Label: f.Proof.Label}
	}
	r.Score = score.Score(fs, score.Deps{})
	r.Grade = score.Grade(r.Score)
	r.Verdict = score.Verdict(fs)
}

// Window is the block window the activity was counted in.
type Window struct {
	Network    string    `json:"network"`
	FromHeight int64     `json:"from_height"` // exclusive
	ToHeight   int64     `json:"to_height"`   // inclusive
	From       time.Time `json:"from"`
	To         time.Time `json:"to"`
}

// RuleCount is one rule's aggregate.
type RuleCount struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	Realms   int    `json:"realms"`   // realms with at least one finding
	Findings int    `json:"findings"` // findings in total
	Proven   int    `json:"proven"`   // findings labelled PROVEN
}

// Summary is the publishable census: numbers only, no realm names.
type Summary struct {
	Window         Window         `json:"window"`
	ScannerVersion string         `json:"scanner_version"`
	RulesetHash    string         `json:"ruleset_hash"`
	Ranked         int            `json:"ranked"`      // realms taken from the top of the ranking
	ActiveRealms   int            `json:"active"`      // realms with any call in the window
	Scanned        int            `json:"scanned"`     // fetched and parsed
	Unavailable    int            `json:"unavailable"` // could not be fetched or parsed
	Files          int            `json:"files"`
	WithFindings   int            `json:"with_findings"`
	WithProven     int            `json:"with_proven"`
	CriticalOrHigh int            `json:"critical_or_high"` // realms with a Critical or High finding, any label
	Grades         map[string]int `json:"grades"`
	Verdicts       map[string]int `json:"verdicts"`
	Labels         map[string]int `json:"labels"` // findings by label
	Rules          []RuleCount    `json:"rules"`  // every rule, in rule order
	MeanScore      float64        `json:"mean_score"`
	Disclaimer     string         `json:"disclaimer"`
}

// Note is the census's reading guide, shown wherever its numbers are.
const Note = "Aggregate numbers only: Bouncer does not name realms in the census. Findings go to each realm's author privately. " +
	"A realm without findings is not proven safe; scores here leave out dependencies."

// Summarize aggregates results. active is the number of realms with any
// activity in the window.
func Summarize(w Window, active int, rs []Result) Summary {
	s := Summary{
		Window:       w,
		RulesetHash:  rules.RulesetHash(),
		Ranked:       len(rs),
		ActiveRealms: active,
		Grades:       map[string]int{"A": 0, "B": 0, "C": 0, "D": 0, "F": 0},
		Verdicts:     map[string]int{score.Clear: 0, score.Review: 0, score.NotRecommended: 0},
		Labels:       map[string]int{report.Proven: 0, report.NotReproduced: 0, report.StaticWarning: 0},
		Disclaimer:   Note,
	}
	byRule := map[string]*RuleCount{}
	var order []string
	for _, r := range rules.All() {
		order = append(order, r.ID())
		byRule[r.ID()] = &RuleCount{Rule: r.ID()}
	}
	total := 0
	for _, r := range rs {
		if !r.Scanned {
			s.Unavailable++
			continue
		}
		s.Scanned++
		s.Files += r.Files
		total += r.Score
		s.Grades[r.Grade]++
		s.Verdicts[r.Verdict]++
		if len(r.Findings) > 0 {
			s.WithFindings++
		}
		proven, severe := false, false
		seen := map[string]bool{}
		for _, f := range r.Findings {
			s.Labels[f.Proof.Label]++
			rc := byRule[f.Rule]
			if rc == nil {
				rc = &RuleCount{Rule: f.Rule}
				byRule[f.Rule] = rc
				order = append(order, f.Rule)
			}
			rc.Severity = f.Severity
			rc.Findings++
			if !seen[f.Rule] {
				seen[f.Rule] = true
				rc.Realms++
			}
			if f.Proof.Label == report.Proven {
				rc.Proven++
				proven = true
			}
			if f.Severity == score.Critical || f.Severity == score.High {
				severe = true
			}
		}
		if proven {
			s.WithProven++
		}
		if severe {
			s.CriticalOrHigh++
		}
	}
	for _, id := range order {
		s.Rules = append(s.Rules, *byRule[id])
	}
	if s.Scanned > 0 {
		s.MeanScore = float64(total) / float64(s.Scanned)
	}
	return s
}

// Markdown renders the summary for docs/census.md.
func (s Summary) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Census of the %d most active realms on %s\n\n", s.Ranked, s.Window.Network)
	fmt.Fprintf(&b, "Activity: successful transactions calling the realm, blocks %d to %d (%s to %s). %d realms had any call in that window.\n\n",
		s.Window.FromHeight+1, s.Window.ToHeight, s.Window.From.UTC().Format("2006-01-02"), s.Window.To.UTC().Format("2006-01-02"), s.ActiveRealms)
	b.WriteString("| | |\n| --- | --- |\n")
	row := func(k string, v any) { fmt.Fprintf(&b, "| %s | %v |\n", k, v) }
	row("Realms scanned", fmt.Sprintf("%d (%d unavailable)", s.Scanned, s.Unavailable))
	row("Files scanned", s.Files)
	row("Realms with any finding", s.WithFindings)
	row("Realms with a Critical or High finding", s.CriticalOrHigh)
	row("Realms with a PROVEN finding", s.WithProven)
	row("Mean score", fmt.Sprintf("%.1f", s.MeanScore))
	b.WriteString("\n| Grade | A | B | C | D | F |\n| --- | --- | --- | --- | --- | --- |\n")
	fmt.Fprintf(&b, "| Realms | %d | %d | %d | %d | %d |\n\n", s.Grades["A"], s.Grades["B"], s.Grades["C"], s.Grades["D"], s.Grades["F"])
	fmt.Fprintf(&b, "| Verdict | Realms |\n| --- | --- |\n| 🟢 No known Critical or High issues | %d |\n| 🟠 Review before integration | %d |\n| 🔴 Not recommended for integration | %d |\n\n",
		s.Verdicts[score.Clear], s.Verdicts[score.Review], s.Verdicts[score.NotRecommended])
	b.WriteString("| Rule | Realms | Findings | PROVEN |\n| --- | --- | --- | --- |\n")
	for _, r := range s.Rules {
		fmt.Fprintf(&b, "| %s | %d | %d | %d |\n", r.Rule, r.Realms, r.Findings, r.Proven)
	}
	fmt.Fprintf(&b, "\nScanner rule set `%s`.\n\n> %s\n", s.RulesetHash[:12], s.Disclaimer)
	return b.String()
}

// Arg is the stats argument of the registry's PublishCensus.
func (s Summary) Arg() string {
	kv := []string{
		fmt.Sprintf("ranked=%d", s.Ranked), fmt.Sprintf("active=%d", s.ActiveRealms),
		fmt.Sprintf("scanned=%d", s.Scanned), fmt.Sprintf("unavailable=%d", s.Unavailable),
		fmt.Sprintf("files=%d", s.Files), fmt.Sprintf("with_findings=%d", s.WithFindings),
		fmt.Sprintf("with_proven=%d", s.WithProven), fmt.Sprintf("critical_or_high=%d", s.CriticalOrHigh),
		fmt.Sprintf("mean_score_x10=%d", int(s.MeanScore*10+0.5)),
	}
	for _, g := range []string{"A", "B", "C", "D", "F"} {
		kv = append(kv, fmt.Sprintf("grade.%s=%d", g, s.Grades[g]))
	}
	for _, v := range []string{score.Clear, score.Review, score.NotRecommended} {
		kv = append(kv, fmt.Sprintf("verdict.%s=%d", v, s.Verdicts[v]))
	}
	for _, r := range s.Rules {
		kv = append(kv, fmt.Sprintf("rule.%s=%d/%d/%d", r.Rule, r.Realms, r.Findings, r.Proven))
	}
	return strings.Join(kv, ";")
}

// PublishArgs are PublishCensus's arguments after cur, in order.
func (s Summary) PublishArgs() []string {
	return []string{
		s.Window.Network, s.RulesetHash,
		fmt.Sprint(s.Window.FromHeight), fmt.Sprint(s.Window.ToHeight),
		fmt.Sprint(s.Window.From.Unix()), fmt.Sprint(s.Window.To.Unix()),
		s.Arg(),
	}
}
