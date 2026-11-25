package census

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/bennytimz/bouncer/internal/report"
	"github.com/bennytimz/bouncer/internal/rules"
)

type fakeTx struct {
	height int64
	calls  [][2]string // caller, pkgpath
}

// fakeIndexer answers getTransactions like tx-indexer: success only,
// block_height in (gt, lt), ascending, at most limit.
func fakeIndexer(t *testing.T, txs []fakeTx) (*httptest.Server, *int) {
	queries := 0
	re := regexp.MustCompile(`gt: (\d+), lt: (\d+)\}\}, order: \{heightAndIndex: ASC\}, limit: (\d+)`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries++
		var body struct{ Query string }
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &body)
		m := re.FindStringSubmatch(body.Query)
		if m == nil {
			t.Errorf("unexpected query %s", body.Query)
			return
		}
		gt, _ := strconv.ParseInt(m[1], 10, 64)
		lt, _ := strconv.ParseInt(m[2], 10, 64)
		limit, _ := strconv.Atoi(m[3])
		var out []map[string]any
		for _, tx := range txs {
			if tx.height <= gt || tx.height >= lt || len(out) == limit {
				continue
			}
			var msgs []map[string]any
			for _, c := range tx.calls {
				msgs = append(msgs, map[string]any{"value": map[string]any{"__typename": "MsgCall", "caller": c[0], "pkg_path": c[1]}})
			}
			msgs = append(msgs, map[string]any{"value": map[string]any{"__typename": "BankMsgSend"}})
			out = append(out, map[string]any{"block_height": tx.height, "messages": msgs})
		}
		json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"getTransactions": out}})
	}))
	t.Cleanup(srv.Close)
	return srv, &queries
}

func TestActivityPagesWithoutLosingABlock(t *testing.T) {
	var txs []fakeTx
	for h := int64(1); h <= 20; h++ {
		// Three transactions per block, so pages of 5 split blocks.
		for i := 0; i < 3; i++ {
			txs = append(txs, fakeTx{h, [][2]string{
				{"g1a" + strconv.Itoa(i), "gno.land/r/demo/busy"},
				{"g1a" + strconv.Itoa(i), "gno.land/r/demo/busy"}, // same tx twice: counts once
			}})
		}
		if h%5 == 0 {
			txs = append(txs, fakeTx{h, [][2]string{{"g1b", "gno.land/r/demo/quiet"}, {"g1b", "gno.land/p/demo/lib"}}})
		}
	}
	srv, queries := fakeIndexer(t, txs)
	got, err := Indexer{URL: srv.URL, PageSize: 5}.Activity(context.Background(), 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	want := []Activity{{"gno.land/r/demo/busy", 60, 3}, {"gno.land/r/demo/quiet", 4, 1}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if *queries < 15 {
		t.Errorf("only %d queries: pages were not split", *queries)
	}

	// Window bounds are (from, to].
	got, _ = Indexer{URL: srv.URL, PageSize: 5}.Activity(context.Background(), 5, 10)
	want = []Activity{{"gno.land/r/demo/busy", 15, 3}, {"gno.land/r/demo/quiet", 1, 1}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("window: got %v, want %v", got, want)
	}
}

func TestActivityRefusesABlockBiggerThanAPage(t *testing.T) {
	var txs []fakeTx
	for i := 0; i < 5; i++ {
		txs = append(txs, fakeTx{3, [][2]string{{"g1a", "gno.land/r/demo/x"}}})
	}
	srv, _ := fakeIndexer(t, txs)
	if _, err := (Indexer{URL: srv.URL, PageSize: 4}).Activity(context.Background(), 0, 5); err == nil {
		t.Fatal("want an error, not a silently short count")
	}
}

func TestSummaryNamesNoRealm(t *testing.T) {
	f := func(rule, sev, label string) report.ProvedFinding {
		return report.ProvedFinding{Finding: rules.Finding{Rule: rule, Severity: sev, File: "a.gno", Line: 1}, Proof: report.Proof{Label: label}}
	}
	rs := []Result{
		{Activity: Activity{Path: "gno.land/r/secret/one", Txs: 9}, Scanned: true, Files: 3, Findings: []report.ProvedFinding{f("B01", "high", report.Proven), f("B01", "high", report.StaticWarning)}},
		{Activity: Activity{Path: "gno.land/r/secret/two", Txs: 5}, Scanned: true, Files: 2, Findings: []report.ProvedFinding{f("B04", "medium", report.StaticWarning)}},
		{Activity: Activity{Path: "gno.land/r/secret/three", Txs: 4}, Scanned: true, Files: 1},
		{Activity: Activity{Path: "gno.land/r/secret/four", Txs: 1}, Error: "fetch: gone"},
	}
	for i := range rs {
		rs[i].Rate()
	}
	s := Summarize(Window{Network: "gnoland-1"}, 40, rs)
	if s.Scanned != 3 || s.Unavailable != 1 || s.WithFindings != 2 || s.WithProven != 1 || s.CriticalOrHigh != 1 || s.Files != 6 || s.ActiveRealms != 40 {
		t.Errorf("summary counts: %+v", s)
	}
	if s.Grades["B"] != 0 || s.Grades["A"] != 2 || s.Grades["C"] != 1 { // 65, 95, 100
		t.Errorf("grades %v", s.Grades)
	}
	b01 := s.Rules[0]
	if b01.Rule != "B01" || b01.Realms != 1 || b01.Findings != 2 || b01.Proven != 1 {
		t.Errorf("B01 %+v", b01)
	}
	j, _ := json.Marshal(s)
	for _, text := range []string{string(j), s.Markdown()} {
		if strings.Contains(text, "secret") || strings.Contains(text, "a.gno") {
			t.Errorf("summary names a realm or file:\n%s", text)
		}
	}
}

// Arg must send exactly the keys the realm's PublishCensus requires.
func TestArgMatchesRealmKeys(t *testing.T) {
	src, err := os.ReadFile("../../realms/r/bouncer/v2/census.gno")
	if err != nil {
		t.Fatal(err)
	}
	block := regexp.MustCompile(`(?s)var censusKeys = \[\]string\{(.*?)\}`).FindSubmatch(src)
	if block == nil {
		t.Fatal("censusKeys not found in the realm")
	}
	var realmKeys []string
	for _, m := range regexp.MustCompile(`"([^"]+)"`).FindAllSubmatch(block[1], -1) {
		realmKeys = append(realmKeys, string(m[1]))
	}
	s := Summarize(Window{Network: "gnoland-1"}, 1, nil)
	var sent []string
	for _, e := range strings.Split(s.Arg(), ";") {
		k, _, _ := strings.Cut(e, "=")
		if !strings.HasPrefix(k, "rule.") {
			sent = append(sent, k)
		}
	}
	if fmt.Sprint(sent) != fmt.Sprint(realmKeys) {
		t.Errorf("Arg keys %v\nrealm keys %v", sent, realmKeys)
	}
	if !strings.Contains(s.Arg(), ";rule.B01=0/0/0;") {
		t.Errorf("every rule is listed, even with no findings: %s", s.Arg())
	}
}
