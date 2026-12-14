package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPublicationReviewRejectsInvalidDraft(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*draft)
		want string
	}{
		{"missing source", func(d *draft) { d.Source = nil }, "选择 SVN 项目"},
		{"stale target", func(d *draft) { d.RemoteOK = false }, "重新检查 Git 目标"},
		{"bad address", func(d *draft) { d.Remote = "https://user:secret@example.org/repo" }, addressHint},
		{"bad rule", func(d *draft) { d.LFSEnabled, d.LFSSize = true, "0" }, "LFS 阈值"},
		{"bad author", func(d *draft) { d.Authors = []author{{}} }, "作者映射"},
		{"duplicate target", func(d *draft) {
			d.Options[0].Selected, d.Options[0].Name = true, d.Main
		}, "引用问题"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := testApp(t)
			sampleSource(a)
			if problem := a.d.review().blocker; problem != "" {
				t.Fatal(problem)
			}
			tc.edit(&a.d)
			if problem := a.d.review().blocker; !strings.Contains(problem, tc.want) {
				t.Fatalf("got %q, want %q", problem, tc.want)
			}
		})
	}
}

func TestConfirmationDetailsKeepDraftAndReturnToReview(t *testing.T) {
	a := testApp(t)
	sampleSource(a)
	a.d.mainlineBase = strings.Repeat("a", 40)
	a.d.remoteRefs = []string{"refs/heads/main"}
	a.d.Source.Externals = []string{"lib", "https://user:secret@example.org/pkg"}
	tt := ui.NewTester(a.view, 1100, 810)
	if !tt.HasText("合入基准") || !tt.HasText("aaaaaaa") || tt.HasText(a.d.mainlineBase) || tt.HasText("secret") {
		t.Fatal(tt.Texts())
	}
	for _, tab := range []string{"作者", "目录", "规则"} {
		if err := tt.Click(tab); err != nil {
			t.Fatal(err)
		}
		if tt.HasText("开始迁移") || !tt.HasText("SVN 外部引用") {
			t.Fatal("details should retain warnings but not the start action", tt.Texts())
		}
	}
	if err := tt.Click("使用 Git LFS"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("返回发布清单"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("开始迁移") || !tt.HasText("50 MiB") || !a.d.LFSEnabled {
		t.Fatal(tt.Texts())
	}
}

func TestReviewActionsStayReachableWithLongLists(t *testing.T) {
	a := testApp(t)
	sampleSource(a)
	for i := range 36 {
		name := fmt.Sprintf("release-%d", i)
		a.d.Options = append(a.d.Options, option{scopeRef{"branches/" + name, "branch", name}, true})
	}
	tt := ui.NewTester(a.view, 1100, 550)
	for _, label := range []string{"修改 Git 目标", "开始迁移"} {
		if r, ok := tt.Find(label); !ok || r.Y < 0 || r.Y+r.H > 550 {
			t.Fatalf("%s outside the window: %v", label, r)
		}
	}
	tt.SetSize(480, 440)
	tt.SetScale(1.5)
	tt.Scroll(240, 270, 0, 1e6)
	if r, ok := tt.Find("开始迁移"); !ok || r.Y < 0 || r.Y+r.H > 440 {
		t.Fatalf("cannot scroll to the action at minimum size: %v", r)
	}
}
