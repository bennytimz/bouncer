package report

import (
	"strings"
	"testing"
)

const vaultBefore = `# Vault v1

Holds 1000000 ugnot.

| Depositor | Balance (ugnot) |
| --- | --- |
|  | 0 |
| g1epc3ed9uq59jwagchav7jzu8cpcy88jvu43a3q | 1000000 |
`

const vaultAfter = `# Vault v1

Holds 1000000 ugnot.

| Depositor | Balance (ugnot) |
| --- | --- |
|  | 0 |
| g1epc3ed9uq59jwagchav7jzu8cpcy88jvu43a3q | 1000000 |
| g1ptmm7ga9ktv2d0evw6qu20ysp8daw7nd5wvxgl | 1000000 |
`

func TestEvidenceDiffVault(t *testing.T) {
	b, a := EvidenceDiff(vaultBefore, vaultAfter)
	wantB := "...\n| Depositor | Balance (ugnot) |\n| --- | --- |\n...\n(absent)"
	wantA := "...\n| Depositor | Balance (ugnot) |\n| --- | --- |\n...\n| g1ptmm7ga9ktv2d0evw6qu20ysp8daw7nd5wvxgl | 1000000 |"
	if b != wantB || a != wantA {
		t.Fatalf("before:\n%s\nafter:\n%s", b, a)
	}
	if strings.Contains(b+a, "|  | 0 |") {
		t.Fatal("unchanged deployer row shown")
	}
}

func TestEvidenceDiffCases(t *testing.T) {
	cases := []struct{ name, before, after, wantB, wantA string }{
		{"same", "x\ny", "x\ny", "x\ny", "x\ny"},
		{"changed line", "a\nb\nc\nd", "a\nB\nc\nd", "...\nb\n...", "...\nB\n..."},
		{"first line", "a\nb", "A\nb", "a\n...", "A\n..."},
		{"removed row", "| k | v |\n| --- | --- |\n| x | 1 |\n| y | 2 |", "| k | v |\n| --- | --- |\n| x | 1 |",
			"| k | v |\n| --- | --- |\n...\n| y | 2 |", "| k | v |\n| --- | --- |\n...\n(absent)"},
		{"two runs, one table", "| k | v |\n| --- | --- |\n| a | 1 |\n| b | 2 |\n| c | 3 |", "| k | v |\n| --- | --- |\n| a | 9 |\n| b | 2 |\n| c | 8 |",
			"| k | v |\n| --- | --- |\n| a | 1 |\n...\n| c | 3 |", "| k | v |\n| --- | --- |\n| a | 9 |\n...\n| c | 8 |"},
		{"balance line", "Holds 5.\n\n| k |\n| --- |\n| a |\n", "Holds 0.\n\n| k |\n| --- |\n| a |\n", "Holds 5.\n...", "Holds 0.\n..."},
	}
	for _, c := range cases {
		b, a := EvidenceDiff(c.before, c.after)
		if b != c.wantB || a != c.wantA {
			t.Errorf("%s:\nbefore %q\nwant   %q\nafter  %q\nwant   %q", c.name, b, c.wantB, a, c.wantA)
		}
	}
}

func TestEvidenceDiffDeterministicAndBounded(t *testing.T) {
	big := strings.Repeat("| r | 1 |\n", 3000)
	b1, a1 := EvidenceDiff("| k | v |\n| --- | --- |\n"+big, "| k | v |\n| --- | --- |\n"+big+"| new | 2 |\n")
	b2, a2 := EvidenceDiff("| k | v |\n| --- | --- |\n"+big, "| k | v |\n| --- | --- |\n"+big+"| new | 2 |\n")
	if b1 != b2 || a1 != a2 || !strings.Contains(a1, "| new | 2 |") || len(a1) > 200 {
		t.Fatalf("got %q / %q", b1, a1)
	}
}
