package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

func refKind(k string) string {
	if k == "tag" {
		return "标签"
	}
	if k == "trunk" {
		return "主线"
	}
	return "分支"
}
func refCount(refs []scopeRef) string {
	b, t := 0, 0
	for _, r := range refs {
		if r.Kind == "tag" {
			t++
		} else {
			b++
		}
	}
	return fmt.Sprintf("%d 个目标分支 · %d 个标签", b, t)
}

// The preview and the run request must validate the same manifest. Rebuild it
// on submit so a change to the scope or the target cannot bypass a warning.
type publicationReview struct {
	manifest
	refIssues map[int]string
	blocker   string
}

func (d draft) review() publicationReview {
	m := d.manifest()
	r := publicationReview{manifest: m, refIssues: m.refErrors(d.remoteRefs)}
	_, _, ruleErr := d.fileRules()
	switch {
	case d.Source == nil:
		r.blocker = "请先选择 SVN 项目"
	case !d.RemoteOK:
		r.blocker = "请重新检查 Git 目标"
	case !validAddress(m.URL, svnAddress) || !validAddress(m.Remote, gitAddress) || !validOptionalAddress(m.Web, pageAddress):
		r.blocker = addressHint
	case len(r.refIssues) > 0:
		r.blocker = fmt.Sprintf("请修正 %d 项引用问题", len(r.refIssues))
	case ruleErr != nil:
		r.blocker = "文件规则 · " + ruleErr.Error()
	default:
		if problem := authorProblem(m.Authors); problem != "" {
			r.blocker = "作者映射 · " + problem
		}
	}
	return r
}

const (
	confirmList = iota
	confirmAuthors
	confirmRules
	confirmDirectory
)

func (a *app) confirmView(c *ui.Context, small bool) {
	if a.d.Source == nil {
		ui.Button(c, "返回选择 SVN 项目").OnClick(func() { a.navigate(0) })
		return
	}
	review := a.d.review()
	panes := func() {
		a.scopePane(c, small, review)
		a.reviewPane(c, small, review)
	}
	if small {
		// One scroll region keeps the order scope → review → run on narrow windows.
		ui.Scroll(c.Key("confirm")).FillWidth().Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Gap(10).Children(panes)
		})
		return
	}
	ui.Row(c).FillWidth().Grow(1).MinHeight(0).AlignItems(ui.Stretch).Gap(10).Children(panes)
}

// Wide panes scroll separately, leaving their controls within reach even
// when the list of SVN paths or Git targets is longer than the window.
func confirmPane(c *ui.Context, small bool, key string, header, body, footer func()) {
	p := sheet(c)
	if !small {
		p = p.Basis(0).Grow(1).MinHeight(0)
	}
	p.Children(func() {
		ui.Row(c).FillWidth().Height(46).Shrink(0).AlignItems(ui.Center).
			Padding(0, 12).BorderWidth(0, 0, 1, 0).BorderColor(line).Children(header)
		content := func() {
			ui.Column(c.Key(key)).FillWidth().Padding(16).Gap(10).Children(body)
		}
		if small {
			content()
		} else {
			ui.Scroll(c.Key(key)).FillWidth().Grow(1).MinHeight(0).Children(content)
		}
		ui.Row(c).FillWidth().Wrap().Shrink(0).AlignItems(ui.Center).Gap(8).
			Padding(12, 14).BorderWidth(1, 0, 0, 0).BorderColor(line).Children(footer)
	})
}

func (a *app) scopePane(c *ui.Context, small bool, review publicationReview) {
	i := a.d.Source
	confirmPane(c, small, "scope", func() {
		sectionTitle(c, glyphFolder, "选择迁移范围")
		ui.Spacer(c)
		ui.Text(c, fmt.Sprintf("锁定修订  r%d", i.Revision)).FontSize(12).TextColor(muted)
	}, func() {
		code(c, i.URL)
		ui.Row(c).Padding(10, 12).Background(theme.Surface).Radius(7).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Icon(c, glyphCheck).FontSize(16).TextColor(accent)
			ui.Text(c, displaySourcePath(i.URL, i.Trunk)).Font("Consolas, Microsoft YaHei UI").Grow(1).MinWidth(0).Selectable()
			hint(c, "主线及历史 · 必选")
		})
		issues := make(map[string]string, len(review.refIssues))
		for idx, issue := range review.refIssues {
			issues[review.Refs[idx].Path] = issue
		}
		a.optionsView(c, "branch", &a.branchesOpen, &a.branchFilter, issues)
		ui.Divider(c)
		a.optionsView(c, "tag", &a.tagsOpen, &a.tagFilter, issues)
	}, func() {
		ui.Button(c, "修改 Git 目标").OnClick(func() { a.navigate(1) })
		ui.Spacer(c)
		ui.Button(c, "刷新 SVN 修订").OnClick(func() { a.inspect(2) })
	})
}

func (a *app) reviewPane(c *ui.Context, small bool, review publicationReview) {
	confirmPane(c, small, fmt.Sprintf("review-%d", a.confirmTab), func() {
		labels := []string{"本次发布清单", "作者", "规则", "目录"}
		tabs := ui.TabsBase(c, &a.confirmTab, len(labels))
		tabs.List.Gap(4).Children(func() {
			for n, label := range labels {
				tab := tabs.Tab(n).Label(label).Cursor(ui.CursorPointer).Padding(5, 9).Radius(7)
				if n == a.confirmTab {
					tab.Background(theme.Surface).Border(1, line).FontWeight(600)
				} else if tab.Hovered() {
					tab.Background(theme.SurfaceHover)
				} else {
					tab.TextColor(muted)
				}
				tab.Children(func() { ui.Text(c, label).SingleLine() })
			}
		})
	}, func() {
		switch a.confirmTab {
		case confirmList:
			a.releaseList(c, review)
		case confirmAuthors:
			title(c, "本次作者映射")
			hint(c, "默认沿用作者库。这里的修改仅应用到本次迁移。")
			a.authorsView(c)
		case confirmRules:
			a.fileRulesView(c)
		case confirmDirectory:
			title(c, "工作目录")
			hint(c, "留空时自动创建独立的任务工作目录。")
			field(c, "任务工作目录（可选）", &a.d.Workdir, "默认由应用为每个任务创建")
		}
	}, func() {
		i := a.d.Source
		ui.Column(c).Basis(0).Grow(1).MinWidth(0).Gap(4).Children(func() {
			hint(c, refCount(review.Refs))
			if review.blocker != "" {
				ui.Text(c, review.blocker).TextColor(warn).FontSize(12).Role(ui.RoleAlert)
			}
			if len(i.Externals) > 0 || i.ExternalWarning != "" {
				ui.Text(c, "请核对 SVN 外部引用").TextColor(warn).FontSize(12)
			}
		})
		if a.confirmTab == confirmList {
			primary(c, "开始迁移", review.blocker != "", func() { a.execute(false) })
		} else {
			ui.Button(c, "返回发布清单").OnClick(func() { a.confirmTab = confirmList })
		}
	})
}

func (a *app) releaseList(c *ui.Context, review publicationReview) {
	i := a.d.Source
	switch {
	case !a.d.RemoteOK:
		hint(c, "目标 · 待重新检查")
	case review.MainlineBase != "":
		hint(c, "目标 · 合并到已有 Git 分支  /  "+a.d.Main)
	default:
		hint(c, "目标 · 新建 Git 分支  /  "+a.d.Main)
	}
	code(c, review.Remote)
	for j, r := range review.Refs {
		ui.Divider(c)
		ui.Column(c.Key(r.Kind + "\n" + r.Path)).Gap(5).Children(func() {
			hint(c, fmt.Sprintf("%s  %s", refKind(r.Kind), displaySourcePath(i.URL, r.Path)))
			code(c, "→  "+r.fullRef())
			switch {
			case review.refIssues[j] != "":
				ui.Text(c, review.refIssues[j]).TextColor(warn).Selectable()
			case !a.d.RemoteOK:
				hint(c, "待重新检查")
			case r.Kind == "trunk" && review.MainlineBase != "":
				hint(c, fmt.Sprintf("合入基准  %.8s", review.MainlineBase))
			case r.Kind != "trunk":
				hint(c, "新建"+refKind(r.Kind))
			}
		})
	}
	ui.Divider(c)
	if n := len(review.Authors); n > 0 {
		hint(c, fmt.Sprintf("本次覆盖 %d 位作者的身份", n))
	}
	if len(review.ExcludeGlobs) > 0 {
		hint(c, "排除路径 · "+strings.Join(review.ExcludeGlobs, "，"))
	}
	if review.LFSThreshold != nil {
		hint(c, fmt.Sprintf("Git LFS · 阈值 %d MiB", *review.LFSThreshold))
	}
	if !a.d.ExcludeEnabled && !a.d.LFSEnabled {
		hint(c, "保留全部版本化文件")
	}
	if a.d.Workdir != "" {
		hint(c, "工作目录 · "+a.d.Workdir)
	}
	if i.ExternalWarning != "" {
		ui.Text(c, safeDiagnostic(i.ExternalWarning)).TextColor(warn).Selectable()
	}
	if len(i.Externals) > 0 {
		ui.Text(c, "SVN 外部引用需单独迁移").TextColor(warn).Bold()
		for _, e := range i.Externals {
			if !strings.Contains(e, "://") {
				code(c, e)
			}
		}
	}
	notice := "推送前会复查目标。若分支变动，请重新检查 Git 目标。"
	if review.MainlineBase != "" {
		notice = "保留双方历史。文件冲突或目标分支变动时停止推送。"
	}
	ui.Text(c, notice).FontSize(12).TextColor(muted).LineHeight(1.5).
		Padding(10, 12).Background(theme.Surface).Radius(7).Selectable()
}

func (a *app) fileRulesView(c *ui.Context) {
	title(c, "历史与文件规则")
	hint(c, fmt.Sprintf("还原所选路径至 r%d 的修订，追溯复制和改名前的祖先。Git 不记录空目录及一般 SVN 属性。", a.d.Source.Revision))
	ui.Checkbox(c, &a.d.ExcludeEnabled, "排除匹配的文件")
	if a.d.ExcludeEnabled {
		hint(c, "相对每个选定来源的路径，每行一个 glob 表达式。")
		ui.TextArea(c, &a.d.Exclusions).Label("排除规则").Placeholder("*.tmp").Height(78)
	}
	ui.Checkbox(c, &a.d.LFSEnabled, "使用 Git LFS")
	if a.d.LFSEnabled {
		field(c, "大文件阈值（MiB）", &a.d.LFSSize, "50")
	}
}

func (a *app) optionsView(c *ui.Context, kind string, open *bool, filter *string, issues map[string]string) {
	total, selected := 0, 0
	for _, o := range a.d.Options {
		if o.Kind == kind {
			total++
			if o.Selected {
				selected++
			}
		}
	}
	name := refKind(kind)
	caption := fmt.Sprintf("%s    已选 %d / %d", name, selected, total)
	ui.Collapsible(c.Key(kind), caption, open, func() {
		ui.Column(c).Gap(6).Padding(4).Children(func() {
			if total == 0 {
				hint(c, "此目录下没有可选"+name)
				return
			}
			if total > 5 {
				ui.TextInput(c.Key("filter"), filter).Placeholder("查找" + name).Label("查找" + name)
			}
			for idx := range a.d.Options {
				o := &a.d.Options[idx]
				if o.Kind != kind || !strings.Contains(strings.ToLower(o.Path), strings.ToLower(*filter)) {
					continue
				}
				ui.Column(c.Key(o.Path)).Gap(4).Children(func() {
					ui.Checkbox(c, &o.Selected, o.Path)
					if o.Selected {
						field(c, "目标"+name+"名", &o.Name, "Git 引用名")
						if issue := issues[o.Path]; issue != "" {
							ui.Text(c, issue).FontSize(12).TextColor(warn).Selectable()
						}
					}
				})
			}
		})
	})
}
func (a *app) scanAuthors(scope *authorScope) {
	if scope == nil {
		return
	}
	req := authRequest("scan_authors", "url", scope.url, "svn_credential_id", scope.credential)
	req["revision"], req["paths"] = scope.revision, scope.paths
	var rows []scannedAuthor
	a.start("扫描所选 SVN 路径的作者", func() error {
		return a.engine.call(req, &rows, nil)
	}, func(err error) {
		if err != nil || !scope.matches(a.d.authorScope()) {
			return
		}
		p := &a.authorsPage
		p.scanScope, p.scanned, p.editingOverride = scope, rows, ""
		a.authorsOpen = true
	})
}

func (a *app) authorsView(c *ui.Context) {
	scope, p := a.d.authorScope(), &a.authorsPage
	if !p.scanScope.matches(scope) {
		p.scanScope, p.scanned, p.editingOverride = nil, nil, ""
		ui.Button(c, "查看本次作者").OnClick(func() { a.scanAuthors(scope) })
		a.manualOverridesView(c, nil)
		return
	}
	overrides := make(map[string]int, len(a.d.Authors))
	for i, r := range a.d.Authors {
		overrides[r.SVNUser] = i
	}
	scanned := make(map[int]bool)
	for _, row := range p.scanned {
		if idx, ok := overrides[row.SVNUser]; ok {
			scanned[idx] = true
		}
	}
	ui.Collapsible(c, fmt.Sprintf("本次作者 · %d 位", len(p.scanned)), &a.authorsOpen, func() {
		ui.Column(c).Gap(8).Children(func() {
			ui.Button(c, "重新扫描").OnClick(func() { a.scanAuthors(scope) })
			for _, row := range p.scanned {
				ui.Column(c.Key(row.SVNUser)).Gap(4).Children(func() {
					idx, overridden := overrides[row.SVNUser]
					a.confirmAuthorRow(c, row, idx, overridden)
				})
			}
		})
	})
	a.manualOverridesView(c, scanned)
}

func (a *app) confirmAuthorRow(c *ui.Context, row scannedAuthor, idx int, overridden bool) {
	p := &a.authorsPage
	identity, source := row.author, "默认身份"
	if row.InLibrary {
		source = "来自作者库"
	}
	if overridden {
		identity, source = a.d.Authors[idx], "仅本次"
	}
	ui.Row(c).Wrap().Gap(8).Children(func() {
		ui.Text(c, row.SVNUser).Bold()
		ui.Text(c, source).FontSize(13).TextColor(accent)
	})
	editing := overridden && p.editingOverride == row.SVNUser
	if editing {
		field(c, "Git 姓名", &a.d.Authors[idx].Name, "姓名")
		field(c, "Git 邮箱", &a.d.Authors[idx].Email, "name@example.org")
	} else {
		hint(c, identity.Name+" <"+identity.Email+">")
	}
	ui.Row(c).Wrap().Gap(6).Children(func() {
		if editing {
			ui.Button(c, "完成编辑").Disabled(identity.problem() != "").OnClick(func() { p.editingOverride = "" })
		} else {
			ui.Button(c, "仅修改本次").OnClick(func() {
				if !overridden {
					a.d.Authors = append(a.d.Authors, row.author)
				}
				p.editingOverride = row.SVNUser
			})
		}
		if overridden {
			ui.Button(c, "撤销覆盖").OnClick(func() {
				a.d.Authors = slices.Delete(a.d.Authors, idx, idx+1)
				if p.editingOverride == row.SVNUser {
					p.editingOverride = ""
				}
			})
		}
	})
}

func (a *app) manualOverridesView(c *ui.Context, scanned map[int]bool) {
	p := &a.authorsPage
	open := func(index int, entry author) {
		p.manual = manualOverrideEditor{open: true, index: index, entry: entry}
	}
	for i, r := range a.d.Authors {
		if scanned[i] {
			continue
		}
		user := r.SVNUser
		if user == "" {
			user = "未填写 SVN 用户名"
		}
		ui.Column(c.Key(fmt.Sprintf("manual-%d", i))).Gap(4).Children(func() {
			ui.Row(c).Wrap().Gap(8).Children(func() {
				ui.Text(c, user).Bold()
				ui.Text(c, "仅本次").FontSize(13).TextColor(accent)
			})
			hint(c, r.Name+" <"+r.Email+">")
			ui.Row(c).Wrap().Gap(6).Children(func() {
				ui.Button(c, "编辑映射").Label("编辑 " + user).OnClick(func() { open(i, r) })
				ui.Button(c, "撤销覆盖").Label("移除 " + user).OnClick(func() {
					a.d.Authors = slices.Delete(a.d.Authors, i, i+1)
				})
			})
		})
	}
	ui.Button(c, "手动添加映射").OnClick(func() { open(-1, author{}) })
	m := &p.manual
	ui.Modal(c, &m.open, func() {
		title(c, "本次作者映射")
		field(c, "SVN 用户名", &m.entry.SVNUser, "提交时使用的用户名")
		field(c, "Git 姓名", &m.entry.Name, "姓名")
		field(c, "Git 邮箱", &m.entry.Email, "name@example.org")
		if m.problem != "" {
			ui.Text(c, m.problem).TextColor(warn)
		}
		ui.Row(c).Wrap().Gap(6).Children(func() {
			primary(c, "应用到本次", false, func() {
				r := m.entry.trimmed()
				m.problem = r.problem()
				if m.problem != "" {
					return
				}
				for i, existing := range a.d.Authors {
					if i != m.index && existing.SVNUser == r.SVNUser {
						m.problem = "该 SVN 用户名已有本次覆盖"
						return
					}
				}
				if m.index >= 0 {
					a.d.Authors[m.index] = r
				} else {
					a.d.Authors = append(a.d.Authors, r)
				}
				m.open = false
			})
			ui.Button(c, "取消").OnClick(func() { m.open = false })
		})
	})
}
