package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *app) continueDraft() {
	d, err := readDraft(a.draftPath())
	if err != nil {
		a.problem = err.Error()
		return
	}
	if d == nil {
		a.stored = nil
		a.problem = "未找到上次保存的草稿"
		return
	}
	a.d = *d
	a.custom = d.Trunk != "trunk" || d.Branches != "branches" || d.Tags != "tags"
	a.msg, a.problem = "已恢复草稿", ""
	a.frozen = false
}

func (a *app) sourceView(c *ui.Context) {
	if a.stored != nil && a.d.Address == "" {
		ui.Row(c).FillWidth().Padding(12, 16).Background(tint).Radius(10).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Icon(c, glyphHistory).Size(16, 16).TextColor(accent)
			ui.Column(c).MinWidth(0).Grow(1).Gap(3).Children(func() {
				ui.Text(c, "上次草稿").Bold()
				ui.Text(c, a.stored.Address).TextColor(muted).SingleLine()
			})
			ui.Button(c, "继续草稿").OnClick(a.continueDraft)
		})
	}
	connected := a.tree != nil || a.d.Project != ""
	panel(c).FillWidth().Gap(12).Children(func() {
		sectionTitle(c, glyphFolder, "选择 SVN 项目")
		hint(c, "连接仓库后选择项目，也可以直接粘贴主线、分支或子项目的地址。")
		ui.Text(c, "仓库或项目地址").FontSize(13).Bold()
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			old := a.d.Address
			if a.addressInput(c, "仓库或项目地址", &a.d.Address, "https://svn.example.org/repos/team", svnAddress).Basis(0).Grow(1).Changed() {
				if !sameHost(old, a.d.Address) {
					a.d.SVNID = ""
				}
				a.tree = nil
				a.d.Project = ""
				a.d.clearSource()
				a.frozen = false
				a.msg, a.problem = "", ""
			}
			if connected {
				ui.Button(c, "重新连接").MinHeight(33).OnClick(a.connect)
			} else {
				primary(c, "连接", strings.TrimSpace(a.d.Address) == "", a.connect)
			}
		})
		ui.Collapsible(c, a.credentialSummary("SVN 凭据", a.d.SVNID), &a.svnAuth.open, func() { a.authView(c, true, &a.svnAuth, &a.d.SVNID, false) })
	})
	if a.tree == nil && a.d.Project == "" {
		return
	}
	panel(c).FillWidth().Gap(12).Children(func() {
		sectionTitle(c, glyphList, "项目目录")
		if a.tree != nil {
			_, height := c.Size()
			ui.Scroll(c.Key("dirs")).FillWidth().Height(max(126, min(272, height-616))).
				Background(theme.Surface).Radius(8).Padding(8).Children(func() {
				treeTheme := *theme
				treeTheme.Background = theme.Surface
				treeTheme.Accent, treeTheme.InactiveAccent, treeTheme.AccentText = tint, tint, accent
				ui.Themed(c, &treeTheme).Children(func() { ui.Tree(c, func() { a.treeItem(c, a.tree) }) })
			})
		}
		code(c, a.d.Project)
		label := "迁移主线 · " + displaySourcePath(a.d.Project, a.d.Trunk)
		if a.d.autoBranchSubdir() {
			label = "迁移主线 · 将检查 trunk，若不存在则使用当前目录"
		} else if a.d.Source != nil {
			label += fmt.Sprintf(" · 已读取 r%d", a.d.Source.Revision)
		}
		hint(c, label)
		ui.Collapsible(c, "自定义目录布局", &a.custom, func() {
			ui.Column(c).Gap(8).Padding(8).Children(func() {
				hint(c, "路径相对于所选目录。主线留空表示当前目录，分支和标签目录可留空。")
				for _, f := range []struct {
					label string
					v     *string
					value string
				}{
					{"主线路径", &a.d.Trunk, "当前目录"}, {"分支父目录", &a.d.Branches, "可选"}, {"标签父目录", &a.d.Tags, "可选"},
				} {
					if field(c, f.label, f.v, f.value).Changed() {
						a.d.LayoutEdited = true
						a.d.clearSource()
						a.frozen = false
						a.problem = ""
					}
				}
			})
		})
		ui.Divider(c)
		ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
			primary(c, "下一步 · Git 目标", a.d.Project == "", func() {
				if a.d.Source != nil {
					a.navigate(1)
				} else {
					a.inspect(1)
				}
			})
		})
	})
}

func (a *app) treeItem(c *ui.Context, n *directory) {
	var open *bool
	var children func()
	if !n.Loaded || len(n.Children) > 0 {
		open = &n.Open
		children = func() {
			for _, child := range n.Children {
				a.treeItem(c, child)
			}
		}
	}
	item := ui.TreeItem(c.Key(n.URL), n.Name, open, children).Selected(n.URL == a.d.Project)
	if item.Clicked() && a.busy == "" {
		a.chooseProject(n.URL)
	}
	if n.Open && !n.Loaded && a.busy == "" {
		a.browse(n, "")
	}
}
func displaySourcePath(project, relative string) string {
	if relative != "" {
		return relative
	}
	if dir := mainlineDirectory(project); dir != "" {
		return dir
	}
	if dir := nestedBranchPath(project); dir != "" {
		return dir
	}
	return "当前目录"
}
