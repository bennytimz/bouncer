package bouncer

import (
	"chain"
	"chain/runtime"

	"gno.land/p/nt/avl/v0"
	"gno.land/p/nt/seqid/v0"
)

// DisputeRecord is a challenge to an attestation, backed by a different report.
type DisputeRecord struct {
	ID            uint64
	PkgPath       string
	AttestationID uint64 // the attestation disputed (the latest at filing time)
	ReportHash    string // the disputer's report
	Note          string
	Filer         address
	Height        int64
	Resolved      bool
	Resolution    string
}

type dispute struct {
	d DisputeRecord
}

func disputeKey(id uint64) string { return seqid.ID(id).String() }

// Dispute files a challenge against the latest attestation of pkgpath,
// backed by a report with a different hash. One open dispute per filer
// per package.
func Dispute(cur realm, pkgpath, reportHash, note string) uint64 {
	if !cur.IsCurrent() {
		panic("invalid realm")
	}
	filer := cur.Previous().Address()
	rec := getRecord(pkgpath)
	if rec == nil {
		panic("no attestation to dispute")
	}
	latest := rec.history[len(rec.history)-1]
	if !isHex64(reportHash) {
		panic("report hash must be 64 lowercase hex characters")
	}
	if reportHash == latest.ReportHash {
		panic("a dispute needs a report that differs from the attested one")
	}
	if note == "" || len(note) > maxNoteLen {
		panic("note must be 1 to 280 bytes")
	}
	if hasOpenDispute(pkgpath, filer) {
		panic("you already have an open dispute on this package")
	}
	id := uint64(disputeID.Next())
	disputes.Set(disputeKey(id), &dispute{d: DisputeRecord{
		ID:            id,
		PkgPath:       pkgpath,
		AttestationID: latest.ID,
		ReportHash:    reportHash,
		Note:          note,
		Filer:         filer,
		Height:        runtime.ChainHeight(),
	}})
	setIn(disputesByPkg, pkgpath, disputeKey(id))
	openByFiler.Set(pkgpath+" "+filer.String(), true)
	openDisputes.Set(pkgpath, openDisputeCount(pkgpath)+1)
	chain.Emit("Disputed", "id", disputeKey(id), "pkgpath", pkgpath, "filer", filer.String(), "report_hash", reportHash)
	return id
}

// ResolveDispute closes a dispute with a resolution note. Admin or an
// attester.
func ResolveDispute(cur realm, id uint64, resolution string) {
	if !cur.IsCurrent() {
		panic("invalid realm")
	}
	caller := cur.Previous().Address()
	if caller != admin && !attesters.Has(string(caller)) {
		panic("admin or attester only")
	}
	if resolution == "" || len(resolution) > maxNoteLen {
		panic("resolution must be 1 to 280 bytes")
	}
	v := disputes.Get(disputeKey(id))
	if v == nil {
		panic("no such dispute")
	}
	d := v.(*dispute)
	if d.d.Resolved {
		panic("dispute already resolved")
	}
	d.d.Resolved = true
	d.d.Resolution = resolution
	openByFiler.Remove(d.d.PkgPath + " " + d.d.Filer.String())
	if n := openDisputeCount(d.d.PkgPath) - 1; n > 0 {
		openDisputes.Set(d.d.PkgPath, n)
	} else {
		openDisputes.Remove(d.d.PkgPath)
	}
	chain.Emit("DisputeResolved", "id", disputeKey(id), "pkgpath", d.d.PkgPath)
}

// hasOpenDispute reports whether pkgpath has an open dispute (by filer, or
// by anyone if filer is ""). It reads indexes, never the list of every
// dispute: Check calls it inside other realms' transactions, so disputes
// on other packages, which anyone can file, must not make it more expensive.
func hasOpenDispute(pkgpath string, filer address) bool {
	if filer == "" {
		return openDisputeCount(pkgpath) > 0
	}
	return openByFiler.Has(pkgpath + " " + filer.String())
}

func openDisputeCount(pkgpath string) int {
	if v := openDisputes.Get(pkgpath); v != nil {
		return v.(int)
	}
	return 0
}

// OpenDisputes returns the number of open disputes on pkgpath.
func OpenDisputes(pkgpath string) int { return openDisputeCount(pkgpath) }

// DisputesFor returns copies of every dispute on pkgpath, oldest first.
func DisputesFor(pkgpath string) []DisputeRecord {
	return recentDisputes(pkgpath, 0)
}

// recentDisputes returns copies of pkgpath's newest limit disputes (all if
// limit is 0), oldest first.
func recentDisputes(pkgpath string, limit int) []DisputeRecord {
	out := []DisputeRecord{}
	v := disputesByPkg.Get(pkgpath)
	if v == nil {
		return out
	}
	v.(*avl.Tree).ReverseIterate("", "", func(k string, _ any) bool {
		out = append(out, disputes.Get(k).(*dispute).d)
		return limit > 0 && len(out) >= limit
	})
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// DisputeCount returns the number of disputes ever filed on pkgpath.
func DisputeCount(pkgpath string) int {
	if v := disputesByPkg.Get(pkgpath); v != nil {
		return v.(*avl.Tree).Size()
	}
	return 0
}

// Reply lets the author of an address-namespace package answer its
// Passport and, optionally, name the fixed version (successor) in the same
// namespace.
func Reply(cur realm, pkgpath, note, successor string) {
	if !cur.IsCurrent() {
		panic("invalid realm")
	}
	caller := cur.Previous().Address()
	author, ok := authorOf(pkgpath)
	if !ok {
		panic("only address-namespace packages have a verified author")
	}
	if caller != author {
		panic("author only")
	}
	rec := getRecord(pkgpath)
	if rec == nil {
		panic("no attestation to reply to")
	}
	if note == "" || len(note) > maxNoteLen {
		panic("note must be 1 to 280 bytes")
	}
	if successor != "" {
		if !validPkgPath(successor) || successor == pkgpath {
			panic("invalid successor path")
		}
		if sa, ok := authorOf(successor); !ok || sa != author {
			panic("the successor must be in the same address namespace")
		}
	}
	if len(rec.replies) >= maxReplies {
		panic("reply limit reached for this package")
	}
	rec.replies = append(rec.replies, AuthorReply{Author: caller, Note: note, Successor: successor, Height: runtime.ChainHeight()})
	chain.Emit("Replied", "pkgpath", pkgpath, "author", caller.String(), "successor", successor)
}
