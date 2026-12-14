package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestLibrarySettingsAdaptToDetailWidth(t *testing.T) {
	// At the sidebar breakpoint even a large window can have a small detail pane.
	var value string
	width := float32(295)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(width).Children(func() {
			librarySetting(c, "SSH 私钥路径", "", true, func() {
				libraryInput(c, "私钥文件", &value, "id_ed25519")
			})
		})
	}, 1000, 440)
	for _, pane := range []float32{295, 580} {
		width = pane
		tt.Frame()
		label, hasLabel := tt.Find("SSH 私钥路径")
		field, hasField := tt.Find("私钥文件")
		if !hasLabel || !hasField || field.X < 0 || field.X+field.W > width || field.W < 200 {
			t.Fatalf("pane %v: field %v label %v", width, field, label)
		}
		stacked := field.Y >= label.Y+label.H
		if stacked != (width == 295) {
			t.Fatalf("pane %v: field %v label %v", width, field, label)
		}
	}
}

func TestDiagnosticReportRedactsToolMetadata(t *testing.T) {
	const raw = "https://alice:private@server.example.org/repos"
	a := testApp(t)
	a.doctorOpen = true
	a.tools = []toolStatus{
		{Name: "svn", Status: "missing", Detail: raw, Hint: raw},
		{Name: "git", Available: true, Version: raw, Purpose: raw},
	}
	tt := ui.NewTester(a.diagnosisView, 480, 440)
	if tt.HasText("private") || !tt.HasText("记录中的地址已隐藏") {
		t.Fatal("diagnostic report should not include a raw URL with credentials")
	}
	if err := tt.Click("关闭诊断"); err != nil || a.doctorOpen {
		t.Fatalf("close must remain accessible on a short window: %v", err)
	}
}

func TestCredentialFormOnMinimumWindow(t *testing.T) {
	a := testApp(t)
	a.openLibrary("credentials")
	page := &a.credentialPage
	page.selectProfile(credentialProfile{Kind: gitToken, Name: "发布", Username: "alice"})
	tt := ui.NewTester(a.view, 480, 440)
	tt.SetScale(1.5)
	tt.Scroll(210, 260, 0, 1000)
	save, ok := tt.Find("保存凭据")
	if !ok || save.Y < 0 || save.Y+save.H > 440 || save.X+save.W > 480 || !tt.HasText("请填写访问令牌") {
		t.Fatalf("save action or missing-field hint unreachable: %v", save)
	}
	page.edit.secret = "temporary"
	tt.Frame()
	if tt.HasText("请填写访问令牌") {
		t.Fatal("an entered token should clear the missing-field hint")
	}
	if tt.HasText("temporary") {
		t.Fatal("the token must remain masked")
	}
	tt.Scroll(210, 260, 0, -1000)
	if err := tt.Click("返回列表"); err != nil || page.edit.secret != "" {
		t.Fatalf("leaving the detail pane must discard unsaved input: %v", err)
	}
}
