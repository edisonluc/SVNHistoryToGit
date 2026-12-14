package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTimelineUsesAcknowledgedProgressAndRecoveryActions(t *testing.T) {
	a := testApp(t)
	sampleSource(a)
	a.d.Step = 3
	a.job = job{ID: "migration", Manifest: a.d.manifest()}
	tt := ui.NewTester(a.view, 1100, 810)
	for _, tc := range []struct {
		stage, failed      string
		running, published bool
		completed          int
		shown, hidden      string
	}{
		{"convert", "", true, false, 0, "进行中", "重新转换"},
		{"verify", "", true, false, 1, "正在核验历史与文件", "查看差异"},
		{"verify", "", false, false, 1, "任务待恢复", "进行中"},
		{"failed", "verify", false, false, 1, "查看差异", "重试推送"},
		{"failed", "verify", true, false, 1, "正在准备重试", "查看差异"},
		{"failed", "push", false, true, 2, "重试推送", "修改清单后新建任务"},
		{"remote_verify", "", true, true, 3, "正在核对远端引用", "重新核对远端"},
		{"remote_verify", "remote_verify", false, true, 3, "重新核对远端", "重试推送"},
		{"completed", "", false, true, 4, "迁移完成", "待核对"},
	} {
		a.running, a.job.PublicationStarted = tc.running, tc.published
		a.job.Stage, a.job.FailedStage = tc.stage, tc.failed
		tt.Frame()
		done := 0
		for _, label := range tt.Texts() {
			if label == "已完成" {
				done++
			}
		}
		if done != tc.completed || !tt.HasText(tc.shown) || tt.HasText(tc.hidden) {
			t.Fatalf("unexpected result for %+v: %v", tc, tt.Texts())
		}
	}
}

func TestVerifyFailureRevealsSanitizedDetails(t *testing.T) {
	a := testApp(t)
	sampleSource(a)
	a.d.Step = 3
	a.job = job{ID: "migration", Manifest: a.d.manifest(), Stage: "failed", FailedStage: "verify", Message: "文件内容不同"}
	a.logs = []string{"内容不一致  src/main.go", "https://user:private@svn.example.org/a"}
	tt := ui.NewTester(a.view, 1100, 810)
	if !tt.HasText("修改清单后新建任务") || tt.HasText("src/main.go") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("查看差异"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("src/main.go") || tt.HasText("private") || !tt.HasText("记录中的地址已隐藏") {
		t.Fatal(tt.Texts())
	}
}

func TestHistorySummaryDoesNotGuessFailedStage(t *testing.T) {
	a := testApp(t)
	a.library = "history"
	a.history = []job{{ID: "one", Title: "WebPortal", Stage: "failed", Message: "断开连接"}}
	tt := ui.NewTester(a.view, 1100, 810)
	if !tt.HasText("打开任务查看中断阶段") || tt.HasText("已完成") || tt.HasText("重试推送") {
		t.Fatal(tt.Texts())
	}
	a.history[0].Stage = "remote_verify"
	tt.Frame()
	if !tt.HasText("待核对") || tt.HasText("迁移完成") {
		t.Fatal(tt.Texts())
	}
}

func TestResultLongPathsKeepCommitActionReachable(t *testing.T) {
	a := testApp(t)
	sampleSource(a)
	a.d.Step = 3
	commit := strings.Repeat("a", 40)
	ref := verifiedRef{Full: "refs/heads/" + strings.Repeat("归档版本", 16), Commit: commit, OID: commit}
	a.job = job{ID: "one", Manifest: a.d.manifest(), Stage: "remote_verify", Verified: []verifiedRef{ref}}
	a.job.Manifest.URL += "/" + strings.Repeat("nested", 20)
	tt := ui.NewTester(a.view, 480, 440)
	tt.SetScale(1.5)
	tt.Scroll(240, 270, 0, 1e6)
	if !tt.HasText("已核验的本地引用") || tt.HasText("已交付的引用") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("复制提交 ID"); err != nil || tt.Clipboard() != commit {
		t.Fatal(err, tt.Clipboard())
	}
}
