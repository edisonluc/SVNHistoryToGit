package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAboutDialogShowsProductInfo(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, 480, 440)
	if err := tt.Click("帮助"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("检查更新"); ok {
		t.Fatal("Help menu still offers an update check")
	}
	if err := tt.Click("关于 " + product.Name); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"当前版本 v" + product.Version, "作者 edisonluc"} {
		if !tt.HasText(label) {
			t.Fatalf("missing %s in %v", label, tt.Texts())
		}
	}
	for _, label := range []string{"https://github.com/edisonluc/SVNHistoryToGit", "检查更新"} {
		if _, ok := tt.Find(label); ok {
			t.Fatalf("unexpected %s in About dialog", label)
		}
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	if a.aboutOpen {
		t.Fatal("About dialog is still open")
	}
}

func TestDesktopDataDirectoryAcrossRename(t *testing.T) {
	base := t.TempDir()
	t.Setenv("APPDATA", base)
	t.Setenv("SVN_HISTORY_TO_GIT_DATA_DIR", "")
	t.Setenv("SVN2GIT_DATA_DIR", "")
	check := func(want string) {
		t.Helper()
		client, err := defaultClient()
		if err != nil || client.dir != want || filepath.Base(client.program) != "svn-history-to-git-cli.exe" {
			t.Fatalf("got %+v, %v; want directory %s", client, err, want)
		}
	}
	current, legacy := filepath.Join(base, "SVNHistoryToGit"), filepath.Join(base, "SVN2Git")
	check(current)
	if err := os.Mkdir(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	check(legacy)
	if err := os.Mkdir(current, 0700); err != nil {
		t.Fatal(err)
	}
	check(current)
	t.Setenv("SVN2GIT_DATA_DIR", filepath.Join(base, "old-custom"))
	check(filepath.Join(base, "old-custom"))
	t.Setenv("SVN_HISTORY_TO_GIT_DATA_DIR", filepath.Join(base, "custom"))
	check(filepath.Join(base, "custom"))
}
