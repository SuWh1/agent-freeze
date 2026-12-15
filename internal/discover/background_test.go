package discover_test

import (
	"testing"

	"github.com/DataMata2/agent-freeze/internal/discover"
	"github.com/DataMata2/agent-freeze/internal/procfs"
	"github.com/DataMata2/agent-freeze/internal/sessions"
)

func spareProcs(hostPID, childPID int) map[int]*procfs.Process {
	sock := "/tmp/spare.sock"
	return map[int]*procfs.Process{
		hostPID: {PID: hostPID, PPID: 1, StartTime: uint64(hostPID), Comm: "claude", Exe: "/x/claude", Cwd: "/home/u",
			Args: []string{"claude", "bg-pty-host", "--bg-pty-host", "/tmp/p.sock", "200", "50", "--", "/x/claude", "--bg-spare", sock}},
		childPID: {PID: childPID, PPID: hostPID, StartTime: uint64(childPID), Comm: "claude", Exe: "/x/claude", Cwd: "/home/u/proj",
			Args: []string{"/x/claude", "--bg-spare", sock}},
	}
}

func TestEnrichClaimedSpareShowsBackgroundChat(t *testing.T) {
	procs := spareProcs(210, 211)
	for pid, p := range spareProcs(220, 221) {
		procs[pid] = p
	}
	procs[300] = &procfs.Process{PID: 300, PPID: 1, StartTime: 300, Comm: "claude", Exe: "/x/claude", Cwd: "/home/u/proj",
		Args: []string{"claude"}}
	gs := discover.Groups(procs, 999)
	discover.Enrich(gs, procs, map[int]sessions.Info{
		211: {PID: 211, SessionID: "0f4e", ProcStart: "211", Kind: "bg", JobID: "job1", Name: "shop check", NameSource: "hook", Status: "busy"},
		300: {PID: 300, SessionID: "win", ProcStart: "300", Kind: "interactive", ParkedJobID: "job1", Name: "audit", NameSource: "user", Status: "idle"},
		221: {PID: 221, SessionID: "spare", ProcStart: "221", Name: "x", NameSource: "user", Status: "idle"},
	})
	groups := map[int]discover.Group{}
	for _, g := range gs {
		groups[g.RootPID] = g
	}
	if g := groups[210]; g.Name != "shop check" || g.SessionID != "0f4e" || g.Status != "busy" || !g.Daemon || g.JobID != "job1" {
		t.Errorf("claimed spare = {name %q session %q status %q daemon %v job %q}, want {shop check 0f4e busy true job1}",
			g.Name, g.SessionID, g.Status, g.Daemon, g.JobID)
	}
	if g := groups[300]; g.ParkedJobID != "job1" {
		t.Errorf("window parked job = %q, want job1", g.ParkedJobID)
	}
	if g := groups[220]; g.Name != "claude bg-spare" || g.SessionID != "" || g.Status != "" || !g.Daemon {
		t.Errorf("unclaimed spare = {name %q session %q status %q daemon %v}, want {claude bg-spare  '' true}",
			g.Name, g.SessionID, g.Status, g.Daemon)
	}
}
