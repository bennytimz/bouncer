package deps

import (
	"context"
	"errors"
	"testing"
)

func TestWalk(t *testing.T) {
	graph := map[string][]string{
		"gno.land/p/a": {"gno.land/p/c", "gno.land/p/b"},
		"gno.land/p/b": {"gno.land/p/c", "gno.land/r/app"}, // a cycle back to the root
		"gno.land/p/c": {"gno.land/p/d"},
		"gno.land/p/d": nil,
	}
	imports := func(_ context.Context, p string) ([]string, error) {
		if p == "gno.land/p/broken" {
			return nil, errors.New("not on chain")
		}
		return graph[p], nil
	}
	got, skipped, err := Walk(context.Background(), "gno.land/r/app", []string{"gno.land/p/b", "gno.land/p/a", "gno.land/p/broken"}, imports)
	if err != nil {
		t.Fatal(err)
	}
	want := "d,gno.land/p/a;d,gno.land/p/b;d,gno.land/p/broken;i,gno.land/p/c;i,gno.land/p/d"
	if Arg(got) != want {
		t.Fatalf("got %s\nwant %s", Arg(got), want)
	}
	if len(skipped) != 1 {
		t.Fatalf("skipped %v", skipped)
	}
}

func TestWalkLimit(t *testing.T) {
	imports := func(_ context.Context, p string) ([]string, error) {
		var out []string
		for i := 0; i < 50; i++ {
			out = append(out, p+"/x"+string(rune('a'+i%26))+string(rune('a'+i/26)))
		}
		return out, nil
	}
	if _, _, err := Walk(context.Background(), "gno.land/r/app", []string{"gno.land/p/a"}, imports); err == nil {
		t.Fatal("no error past MaxDeps")
	}
}

func TestIsGnoLand(t *testing.T) {
	if IsGnoLand("chain/banker") || IsGnoLand("strings") || !IsGnoLand("gno.land/p/nt/avl/v0") {
		t.Fatal("IsGnoLand")
	}
}
