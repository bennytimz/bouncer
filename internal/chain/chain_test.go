package chain

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestParseStringResult(t *testing.T) {
	got, err := ParseStringResult("(\"1 gno.land/r/demo/a\\n\" string)\n")
	if err != nil || got != "1 gno.land/r/demo/a\n" {
		t.Fatalf("got %q, %v", got, err)
	}
	for _, bad := range []string{"(1 uint64)", "", `("a" string) ("b" string)`} {
		if _, err := ParseStringResult(bad); err == nil {
			t.Errorf("%q: want error", bad)
		}
	}
}

func TestUint64Result(t *testing.T) {
	got, err := Uint64Result("(7 uint64)\n\nOK!\nGAS WANTED: 1\n")
	if err != nil || got != "7" {
		t.Fatalf("got %q, %v", got, err)
	}
}

// fakeNode serves vm/qfile from files (path -> content).
func fakeNode(t *testing.T, files map[string]string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		data, _ := hex.DecodeString(strings.TrimPrefix(q.Get("data"), "0x"))
		if q.Get("path") != `"vm/qfile"` {
			t.Errorf("unexpected path %s", q.Get("path"))
		}
		content, ok := files[string(data)]
		if !ok {
			fmt.Fprint(w, `{"result":{"response":{"ResponseBase":{"Error":{"@type":"/vm.InvalidPkgPathError"},"Data":null,"Log":"package not found"}}}}`)
			return
		}
		fmt.Fprintf(w, `{"result":{"response":{"ResponseBase":{"Error":null,"Data":%q,"Log":""}}}}`, base64.StdEncoding.EncodeToString([]byte(content)))
	}))
}

func TestFetchPackage(t *testing.T) {
	p := "gno.land/r/demo/v"
	srv := fakeNode(t, map[string]string{
		p:                       "gnomod.toml\nv.gno\nv_test.gno\nz_filetest.gno\n../evil.gno\nREADME.md\nMy-File.gno",
		p + "/v.gno":            "package v\n",
		p + "/My-File.gno":      "package v\n",
		p + "/gnomod.toml":      "module = \"gno.land/r/demo/v\"\n[replace]\n",
		"gno.land/r/demo/other": "",
	})
	defer srv.Close()
	dir := t.TempDir()
	names, err := NewClient(srv.URL).FetchPackage(context.Background(), p, dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(names, ",") != "v.gno,My-File.gno" {
		t.Fatalf("names %v", names)
	}
	entries, _ := os.ReadDir(dir)
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	sort.Strings(got)
	if strings.Join(got, ",") != "My-File.gno,gnomod.toml,v.gno" {
		t.Fatalf("files %v", got)
	}
	mod, _ := os.ReadFile(filepath.Join(dir, "gnomod.toml"))
	if string(mod) != "module = \"gno.land/r/demo/v\"\ngno = \"0.9\"\n" {
		t.Fatalf("gnomod.toml %q", mod)
	}
	if _, err := NewClient(srv.URL).FetchPackage(context.Background(), "gno.land/r/demo/missing", t.TempDir()); err == nil || !strings.Contains(err.Error(), "package not found") {
		t.Fatalf("err %v", err)
	}
}

func TestErrorMessage(t *testing.T) {
	log := "--= Error =--\nData: vm.InvalidPkgPathError{}\nMsg Traces:\n    0  /gnoroot/gno.land/pkg/sdk/vm/errors.go:89 - package not found: gno.land/r/x/y\nStack Trace:\n    0  /gnoroot/tm2/pkg/errors/errors.go:93\n"
	if got := errorMessage(log); got != "package not found: gno.land/r/x/y" {
		t.Fatalf("%q", got)
	}
	if got := errorMessage("--= Error =--\nsomething broke\n"); got != "something broke" {
		t.Fatalf("%q", got)
	}
}
