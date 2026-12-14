package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Opt-in fixture for the README. No network, user data or credentials are used.
func TestReadmeScreenshots(t *testing.T) {
	out := os.Getenv("SVN2GIT_SCREENSHOTS")
	if out == "" {
		t.Skip("set SVN2GIT_SCREENSHOTS to a screenshot output directory")
	}
	if err := os.MkdirAll(out, 0755); err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	render := func(name string) {
		t.Helper()
		session := ui.NewTester(a.view, 1100, 810)
		file, err := os.Create(filepath.Join(out, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if err := png.Encode(file, session.Image()); err != nil {
			t.Fatal(err)
		}
	}

	const project = "https://svn.example.org/team/FieldNotes"
	const remote = "https://git.example.org/team/field-notes.git"
	a.history = []job{
		{ID: "2026-1130", Title: "https://svn.example.org/team/WebPortal", UpdatedAt: "2026-11-30T10:26:00+08:00", Stage: "remote_verify", Message: "远端连接中断，请重新核对。"},
		{ID: "2026-1126", Title: "https://svn.example.org/team/Docs", UpdatedAt: "2026-11-26T15:32:00+08:00", Stage: "completed", Message: "远端核对通过"},
	}
	a.d.Address, a.d.Project = project, project
	a.tree = &directory{Name: "FieldNotes", URL: project, Open: true, Loaded: true}
	for _, dir := range []string{"branches", "tags", "trunk"} {
		a.tree.Children = append(a.tree.Children, &directory{URL: project + "/" + dir, Name: dir})
	}
	a.msg = "已连接 · r8421 · 3 个子目录"
	render("01-svn-project")

	a.d.apply(inspection{URL: project, UUID: "demo", Revision: 8421, Trunk: "trunk", Branches: []string{"branches/stable", "branches/release-2.0"}, Tags: []string{"tags/v1.0", "tags/v1.1"}})
	a.msg = ""
	a.d.Step = 1
	a.d.Remote, a.d.Web = remote, strings.TrimSuffix(remote, ".git")
	render("02-git-target")

	a.d.Step = 2
	a.d.RemoteOK = true
	a.d.mainlineBase = "8a53c70e119ecab2cbca3cfb17b91920efe6966d"
	a.d.remoteRefs = []string{"refs/heads/main"}
	a.d.Options[0].Selected = true
	render("03-review")

	a.d.Step = 3
	a.job = job{ID: "fa594fc9-f7b6-4c8c-920a-ab34f542aa12", Title: project, UpdatedAt: "2026-12-01T16:45:00+08:00", Stage: "completed", Manifest: a.d.manifest(), CommitCount: 1256, Message: "所有选定引用均已在远端核对通过"}
	for n, oid := range []string{"89092cf14db82b5000ce4c3a2cfdd42046d99e1d", "1ac421daa658e486a9acd2372b21a92de092f504"} {
		a.job.Verified = append(a.job.Verified, verifiedRef{Full: a.job.Manifest.Refs[n].fullRef(), Commit: oid, OID: oid, Files: 642 - n*37, Revisions: 1203 - n*215})
	}
	a.history = append([]job{a.job}, a.history...)
	render("04-result")

	a.openLibrary("authors")
	a.setAuthorBook([]author{{"alice", "Alice Chen", "alice@example.org"}, {"liwei", "李伟", "liwei@example.org"}, {"wanglin", "王林", "wanglin@example.org"}})
	a.editGlobalAuthor(a.authorBook[0])
	render("05-author-library")
	a.openLibrary("history")
	a.historySelection = a.job.ID
	render("06-task-history")
}
