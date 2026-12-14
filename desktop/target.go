package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *app) targetView(c *ui.Context) {
	panel(c).FillWidth().Gap(12).Children(func() {
		sectionTitle(c, glyphBranch, "选择 Git 目标")
		if src := a.d.Source; src != nil {
			ui.Column(c).FillWidth().Gap(4).Background(theme.Surface).Radius(8).Padding(12, 14).Children(func() {
				hint(c, fmt.Sprintf("SVN 来源 · r%d · %s", src.Revision, displaySourcePath(src.URL, src.Trunk)))
				code(c, src.URL)
			})
		}
		old := a.d.Remote
		if a.addressField(c, "克隆地址", &a.d.Remote, "https://git.example.org/team/project.git", gitAddress).Changed() {
			a.d.RemoteOK = false
			a.problem = ""
			if !sameHost(old, a.d.Remote) {
				a.d.GitID = ""
			}
			if !a.d.WebCustom {
				a.d.Web = suggestedWeb(a.d.Remote, a.d.Main)
			}
		}
		if field(c, "目标分支", &a.d.Main, "main").Changed() {
			a.d.RemoteOK = false
			a.problem = ""
			if !a.d.WebCustom {
				a.d.Web = suggestedWeb(a.d.Remote, a.d.Main)
			}
		}
		if !validRefName(a.d.Main) {
			ui.Text(c, "请输入有效的 Git 分支名称").TextColor(warn)
		} else if a.d.RemoteOK && a.d.mainlineBase != "" {
			hint(c, fmt.Sprintf("已检查 · 合入已有分支 %s，基准 %.8s。发生文件冲突时停止推送。", a.d.Main, a.d.mainlineBase))
		} else if a.d.RemoteOK {
			hint(c, "已检查 · 将新建分支 "+a.d.Main)
		} else {
			hint(c, "同名分支已存在时将合入 SVN 主线，保留双方历史。若要单独导入，请填写新的分支名。")
		}
		if a.addressField(c, "仓库网页（可选）", &a.d.Web, "https://git.example.org/team/project", pageAddress).Changed() {
			a.d.WebCustom = a.d.Web != ""
		}
		if strings.ContainsAny(a.d.Web, "?#") && webURL(a.d.Web) {
			hint(c, "此网页地址仅用于本次任务，恢复草稿后需重新填写。")
		}
		ui.Collapsible(c, a.credentialSummary("Git 凭据", a.d.GitID), &a.gitAuth.open, func() { a.authView(c, false, &a.gitAuth, &a.d.GitID, false) })
		ui.Divider(c)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Wrap().Children(func() {
			ui.Button(c, "返回 SVN 项目").OnClick(func() { a.navigate(0) })
			ui.Spacer(c)
			primary(c, "检查目标分支并继续", strings.TrimSpace(a.d.Remote) == "" || !validRefName(a.d.Main), a.checkRemote)
		})
	})
}
