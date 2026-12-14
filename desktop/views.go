package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

var steps = [...]string{"SVN 项目", "Git 目标", "确认迁移", "运行与结果"}

func (a *app) view(c *ui.Context) {
	c.SetTheme(theme)
	if a.d.Step != 3 {
		a.lastAnnouncedStage = ""
	}
	width, _ := c.Size()
	small := width < compactWidth
	c.SetMenuPresentation(ui.PopoverMenus)
	ui.Column(c).Fill().Background(canvas).Font("Segoe UI, Microsoft YaHei UI").TextColor(ink).Children(func() {
		a.titleBar(c, small)
		ui.Row(c).FillWidth().Grow(1).MinHeight(0).AlignItems(ui.Stretch).Padding(0, 8, 0, 0).Children(func() {
			contentWidth := width - 8
			if !small && !a.sidebarHidden {
				a.sidebar(c)
				contentWidth -= sidebarWidth
			} else {
				ui.Box(c).Width(8).Shrink(0)
				contentWidth -= 8
			}
			ui.Column(c.Key(a.library)).Basis(0).Grow(1).MinWidth(0).MinHeight(0).Children(func() {
				if a.library != "" {
					a.libraryView(c, small)
				} else {
					a.wizardWorkspace(c, contentWidth)
				}
			})
		})
		a.statusBar(c)
	})
	a.diagnosisView(c)
	a.aboutView(c)
	if ui.AlertDialog(c, &a.closePrompt, "迁移仍在运行", "关闭窗口后将失去实时进度。再次打开应用可在任务历史中查看状态并恢复。", "关闭窗口", "继续查看") == 0 {
		a.closing = true
		a.win.Close()
	}
	if ui.AlertDialog(c, &a.newPrompt, "新建迁移？", "当前配置将保存为上次草稿。", "返回", "保存并新建") == 1 {
		if a.persist() {
			a.reset()
		}
	}
}

// Earlier steps are reachable until the engine takes ownership of the manifest.
func (a *app) stepBar(c *ui.Context, width float32) {
	ui.Row(c).FillWidth().Height(40).Shrink(0).AlignItems(ui.Center).Padding(0, 4).Gap(4).Children(func() {
		for idx, label := range steps {
			if idx > 0 {
				ui.Text(c, "›").FontSize(15).TextColor(muted)
			}
			current := idx == a.d.Step
			done := idx < a.d.Step
			b := ui.ButtonBase(c.Key(idx)).Label(label).AccessSelected(current).Row().AlignItems(ui.Center).
				Gap(5).Height(29).Padding(0, 6).Radius(7).Disabled(!done || a.d.Step == 3 || a.busy != "").DimDisabled(false).
				OnClick(func() { a.navigate(idx) })
			if done && a.d.Step != 3 && a.busy == "" {
				b.Cursor(ui.CursorPointer)
				if b.Hovered() {
					b.Background(theme.SurfacePressed)
				}
			}
			b.Children(func() {
				col := muted
				if current {
					ui.Box(c).Size(7, 7).Radius(4).Background(inProgress)
					col = ink
				} else if done && width > 540 {
					ui.Icon(c, glyphCheck).Size(13, 13).TextColor(muted)
				}
				t := ui.Text(c, label).FontSize(12).SingleLine().TextColor(col)
				if current {
					t.Bold()
				}
			})
		}
		ui.Spacer(c)
		ui.Text(c, fmt.Sprintf("%d / %d", a.d.Step+1, len(steps))).TextColor(muted).FontSize(12).Margin(0, 10, 0, 0)
	})
}

func (a *app) wizardWorkspace(c *ui.Context, width float32) {
	ui.Column(c).Fill().Gap(7).MinHeight(0).MaxWidth(1240).AlignSelf(ui.Center).Children(func() {
		a.stepBar(c, width)
		step := a.d.Step
		if step == 2 && (a.busy != "" || a.msg != "" || a.problem != "") {
			ui.Scroll(c.Key("feedback")).MaxHeight(80).FillWidth().Children(func() { a.feedback(c) })
		}
		content := ui.Column(c.Key(step)).Grow(1).MinHeight(0).FillWidth().
			Disabled(a.busy != "" && step != 3).DimDisabled(false)
		content.Children(func() {
			if step == 2 {
				a.confirmView(c, width < 740)
				return
			}
			ui.Scroll(c.Key("page")).Fill().MinHeight(0).Children(func() {
				ui.Column(c).FillWidth().Justify(ui.Start).Gap(12).Children(func() {
					if step != 3 {
						a.feedback(c)
					}
					switch step {
					case 0:
						a.sourceView(c)
					case 1:
						a.targetView(c)
					case 3:
						a.resultView(c, width < 740)
					}
				})
			})
		})
	})
}
