package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

const (
	titleBarHeight         = 44
	sidebarWidth   float32 = 216
	listWidth      float32 = 212
	compactWidth           = 800
)

var workspaces = []struct {
	id, name string
	icon     *ui.SVG
}{
	{"", "迁移", glyphBranch}, {"history", "任务历史", glyphHistory},
	{"authors", "作者库", glyphUser}, {"credentials", "凭据库", glyphKey},
}

func (a *app) openLibrary(page string) {
	if a.library == "credentials" && page != a.library {
		a.discardCredentialEditor()
	}
	a.library = page
	a.problem, a.msg = "", ""
}

func (a *app) leaveLibrary() { a.openLibrary("") }

func (a *app) switchWorkspace(page string) {
	if a.busy != "" || page == a.library {
		return
	}
	switch page {
	case "authors":
		a.openAuthors()
	case "credentials":
		a.openCredentials()
	case "history":
		a.openLibrary("history")
		a.loadHistory()
	default:
		a.leaveLibrary()
	}
}

func (a *app) newMigration() {
	if a.busy != "" {
		return
	}
	if a.d.Step < 3 && (a.d.Address != "" || a.d.Remote != "") {
		a.newPrompt = true
		return
	}
	a.leaveLibrary()
	a.reset()
}

// In compact windows the same destinations move to the title bar. The list in
// a library is independent of this navigation and remains usable when collapsed.
func (a *app) navigation(c *ui.Context, compact bool) {
	entry := func(label string, icon *ui.SVG, active bool, action func()) {
		b := ui.ButtonBase(c.Key(label)).Label(label).Radius(8).Cursor(ui.CursorPointer).
			AccessSelected(active).Disabled(a.busy != "").OnClick(action).
			Row().AlignItems(ui.Center)
		if compact {
			b.Size(30, 30).Justify(ui.Center).Tooltip(label)
		} else {
			b.FillWidth().Height(35).Padding(0, 11).Gap(10).Justify(ui.Start)
		}
		if active {
			b.Background(theme.SurfacePressed)
		} else if b.Hovered() {
			b.Background(theme.SurfaceHover)
		}
		b.Children(func() {
			ui.Icon(c, icon).Size(16, 16).TextColor(ink)
			if !compact {
				text := label
				if label == "迁移" {
					text = "当前迁移"
				}
				ui.Text(c, text).FontSize(13).TextColor(ink)
			}
		})
	}
	entry("新建迁移", glyphPlus, false, a.newMigration)
	for _, item := range workspaces {
		entry(item.name, item.icon, item.id == a.library, func() { a.switchWorkspace(item.id) })
	}
}

func (a *app) titleBar(c *ui.Context, small bool) {
	bar := c.TitleBar()
	ui.Row(c).FillWidth().Height(titleBarHeight).Shrink(0).AlignItems(ui.Center).Gap(4).
		Padding(0, 8+bar.Right, 0, 12+bar.Left).DragWindow().KeepFocus().Children(func() {
		if !small {
			ui.Row(c).Width(sidebarWidth - 20).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Image(c, appIconImage).Size(20, 20)
				ui.Text(c, product.Name).FontSize(13).Bold()
				ui.Spacer(c)
				b := ui.ButtonBase(c.Key("sidebar")).Label("切换侧栏").Tooltip("切换侧栏").
					Size(28, 28).Radius(7).Center().Cursor(ui.CursorPointer).OnClick(func() { a.sidebarHidden = !a.sidebarHidden })
				if b.Hovered() {
					b.Background(theme.SurfacePressed)
				}
				b.Children(func() { ui.Icon(c, glyphSidebar).Size(16, 16).TextColor(muted) })
			})
		}
		if small || a.sidebarHidden {
			a.navigation(c, true)
		} else {
			for _, page := range workspaces {
				if page.id == a.library {
					ui.Text(c, page.name).FontSize(13).TextColor(muted).Margin(0, 0, 0, 14)
					break
				}
			}
			if a.library == "" {
				ui.Text(c, "/").TextColor(muted).Margin(0, 4)
				title := "新建迁移"
				if a.d.Step == 3 {
					title = historyName(a.job)
					if title == "" {
						title = "当前任务"
					}
				} else if a.d.Project != "" {
					title = historyName(job{Title: a.d.Project})
				}
				ui.Text(c, title).FontSize(13).MinWidth(0).SingleLine()
			}
		}
		ui.Spacer(c)
		b := ui.ButtonBase(c.Key("more")).Label("帮助").Tooltip("更多操作与帮助").
			Size(30, 28).Radius(7).Cursor(ui.CursorPointer).Center()
		if b.Hovered() {
			b.Background(theme.SurfaceHover)
		}
		b.Children(func() { ui.Icon(c, glyphMore).Size(18, 18).TextColor(ink) })
		b.PopoverMenuButton(func(m *ui.Menu) {
			if m.Item("工具诊断").Disabled(a.busy != "").Chosen() {
				a.diagnose()
			}
			if m.Item("关于 " + product.Name).Chosen() {
				a.aboutOpen = true
			}
		})
	})
}

func (a *app) sidebar(c *ui.Context) {
	ui.Column(c).Width(sidebarWidth).Shrink(0).Gap(2).Padding(0, 10, 0, 10).Children(func() {
		a.navigation(c, false)
		if a.library == "history" {
			ui.Spacer(c)
		} else {
			a.recentTasks(c)
		}
		b := ui.ButtonBase(c.Key("diagnose")).Label("工具诊断").Disabled(a.busy != "").
			FillWidth().Height(34).Padding(0, 11).Radius(8).Row().AlignItems(ui.Center).
			Justify(ui.Start).Gap(10).Cursor(ui.CursorPointer).OnClick(a.diagnose)
		if b.Hovered() {
			b.Background(theme.SurfaceHover)
		}
		b.Children(func() {
			ui.Icon(c, glyphTools).Size(16, 16).TextColor(muted)
			ui.Text(c, "工具诊断").FontSize(13)
		})
	})
}

func (a *app) recentTasks(c *ui.Context) {
	ui.Scroll(c.Key("recents")).MinHeight(0).Grow(1).Children(func() {
		ui.Column(c).FillWidth().Gap(2).Padding(20, 0, 6, 0).Disabled(a.busy != "").Children(func() {
			ui.Text(c, "最近任务").TextColor(muted).FontSize(12).Margin(0, 10, 5, 10)
			if len(a.history) == 0 {
				text := "暂无最近任务"
				if a.historyLoading {
					text = "正在读取…"
				} else if a.historyErr != "" {
					text = "请到任务历史重新读取"
				}
				ui.Text(c, text).TextColor(muted).FontSize(12).Margin(4, 10)
			}
			for _, j := range a.history[:min(len(a.history), 5)] {
				name := historyName(j)
				recordRow(c, j.ID, "预览 "+name, name, historyStage(j), glyphFolder, false, func() {
					a.openLibrary("history")
					a.historySelection = j.ID
				})
			}
		})
	})
}

func (a *app) libraryView(c *ui.Context, small bool) {
	ui.Column(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
		if a.busy != "" || a.problem != "" || a.msg != "" {
			ui.Column(c).FillWidth().Padding(5, 14).Gap(3).Children(func() { a.feedback(c) })
		}
		ui.Column(c).FillWidth().Grow(1).MinHeight(0).Disabled(a.busy != "").DimDisabled(false).Children(func() {
			switch a.library {
			case "authors":
				a.authorsLibraryView(c, small)
			case "credentials":
				a.credentialsLibraryView(c, small)
			case "history":
				a.historyView(c, small)
			}
		})
	})
}

func (a *app) libraryPanes(c *ui.Context, small, editing bool, list, detail func()) {
	ui.Row(c).FillWidth().Grow(1).MinHeight(0).AlignItems(ui.Stretch).Gap(8).Children(func() {
		if !small || !editing {
			side := sheet(c).Clip()
			if small {
				side.Grow(1)
			} else {
				side.Width(listWidth).Shrink(0)
			}
			side.Children(func() {
				section, count := "历史记录", len(a.history)
				switch a.library {
				case "authors":
					section, count = "作者列表", len(a.authorBook)
				case "credentials":
					section, count = "凭据列表", len(a.credentialPage.profiles)
				}
				ui.Row(c).Height(42).Shrink(0).FillWidth().AlignItems(ui.Center).Padding(0, 14).
					BorderWidth(0, 0, 1, 0).BorderColor(line).Children(func() {
					ui.Text(c, section).FontSize(13).Bold()
					ui.Spacer(c)
					ui.Text(c, fmt.Sprint(count)).FontSize(12).TextColor(muted)
				})
				ui.Scroll(c.Key("list")).MinHeight(0).Grow(1).FillWidth().Children(func() {
					ui.Column(c).FillWidth().Padding(10, 8).Gap(6).Justify(ui.Start).Children(list)
				})
			})
		}
		if !small || editing {
			sheet(c).Clip().Basis(0).Grow(1).Children(func() {
				ui.Scroll(c.Key("detail")).Fill().MinHeight(0).Children(func() {
					ui.Column(c).FillWidth().MaxWidth(920).AlignSelf(ui.Start).Justify(ui.Start).Padding(18).Gap(12).Children(detail)
				})
			})
		}
	})
}

func (a *app) statusBar(c *ui.Context) {
	var status, detail string
	switch a.library {
	case "authors":
		status, detail = "作者库", "共享作者映射"
	case "credentials":
		status, detail = "凭据库", "本机凭据"
	case "history":
		status = "任务历史"
	default:
		status = steps[a.d.Step]
		if a.d.Step == 3 {
			if len(a.job.Legacy) == 0 {
				status = resultTitle(a.job, a.running)
			}
			if m := a.job.Manifest; m.Revision > 0 {
				detail = fmt.Sprintf("r%d", m.Revision)
				for _, ref := range m.Refs {
					if ref.Kind == "trunk" {
						detail += "   " + ref.Name
						break
					}
				}
			}
		} else {
			if a.d.Source != nil {
				detail = fmt.Sprintf("r%d", a.d.Source.Revision)
			}
			if a.d.Step >= 1 && a.d.Main != "" {
				detail += "   " + a.d.Main
			}
		}
	}
	if a.busy != "" {
		status = a.busy + "…"
	}
	ui.Row(c).FillWidth().Height(26).Shrink(0).AlignItems(ui.Center).Gap(10).Padding(0, 10).
		Background(canvas).Children(func() {
		ui.Text(c, status).FontSize(11).TextColor(muted).SingleLine()
		ui.Spacer(c)
		if detail != "" {
			ui.Text(c, detail).FontSize(11).TextColor(muted).SingleLine()
		}
	})
}
