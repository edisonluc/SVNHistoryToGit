package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/egoist/mygo/ui"
)

func (a *app) execute(retry bool) {
	if a.running || a.busy != "" {
		return
	}
	var req request
	if retry {
		if a.job.ID == "" || a.job.complete() || len(a.job.Legacy) > 0 {
			return
		}
		req = request{"op": "retry", "id": a.job.ID}
		if a.job.Manifest.SVNID != "" {
			req["svn_credential_id"] = a.job.Manifest.SVNID
		}
		if a.job.Manifest.GitID != "" {
			req["git_credential_id"] = a.job.Manifest.GitID
		}
	} else {
		review := a.d.review()
		if review.blocker != "" {
			return
		}
		m := review.manifest
		req = request{"op": "run", "manifest": m}
		if a.d.Workdir != "" {
			req["workdir"] = a.d.Workdir
		}
		a.persist()
		a.job = job{Manifest: m}
	}
	a.d.Step = 3
	a.running = true
	a.logs = nil
	a.logOpen = false
	var result job
	initialID := a.job.ID
	a.start("运行迁移", func() error {
		id := initialID
		err := a.engine.call(req, &result, func(stage, message string) {
			if stage == "created" {
				id = message
			}
			a.win.Update(func() {
				if stage == "created" {
					a.job.ID = message
				}
				a.job.Stage = stage
				a.job.FailedStage = ""
				a.job.Message = safeDiagnostic(message)
				if len(a.logs) >= 250 {
					a.logs = a.logs[len(a.logs)-249:]
				}
				a.logs = append(a.logs, stageTitle(stage)+"  "+a.job.Message)
			})
		})
		if err != nil && id != "" {
			var saved job
			if getErr := a.engine.call(request{"op": "get", "id": id}, &saved, nil); getErr == nil {
				result = saved
			}
		}
		return err
	}, func(err error) {
		a.running = false
		if result.ID != "" {
			a.job = result
		}
		if err != nil && a.job.ID == "" {
			a.d.Step = 2
			return
		}
		if a.job.ID != "" && !retry && a.stored != nil {
			if e := os.Remove(a.draftPath()); e == nil || os.IsNotExist(e) {
				a.stored = nil
			}
		}
		a.loadHistory()
	})
}
func (a *app) copy(c *ui.Context, label, value string) {
	ui.Button(c, label).OnClick(func() {
		c.WriteClipboardThen(value, func(err error) {
			if err != nil {
				a.problem = err.Error()
			} else {
				a.msg = "已复制"
				a.problem = ""
			}
		})
	})
}
func (a *app) resultView(c *ui.Context, stack bool) {
	j := a.job
	if len(j.Legacy) > 0 {
		a.legacyView(c, j)
		return
	}
	status := resultTitle(j, a.running)
	announcement := status
	if !a.running && j.FailedStage != "" && j.Message != "" {
		announcement += "。" + safeDiagnostic(j.Message)
	}
	if key := j.ID + "\n" + announcement; key != a.lastAnnouncedStage {
		a.lastAnnouncedStage = key
		c.Announce(announcement)
	}
	layout := ui.Column(c)
	if !stack {
		layout.Row().AlignItems(ui.Stretch)
	}
	card := func() ui.Element {
		p := panel(c)
		if !stack {
			p.Basis(0).Grow(1)
		}
		return p
	}
	layout.FillWidth().Gap(12).Children(func() {
		card().Children(func() {
			ui.Text(c, status).FontSize(18).Bold()
			if a.running {
				ui.Progress(c, -1).Label("迁移运行中")
			}
			resultTimeline(c, j, a.running)
			switch {
			case j.complete():
				hint(c, "文件与历史已核验，确认清单上的远端引用已逐项回读匹配。")
			case j.Message != "" && j.Message != j.ID && !(a.running && j.FailedStage != ""):
				msg := ui.Text(c, safeDiagnostic(j.Message)).FontSize(13).LineHeight(1.45).Selectable()
				if !a.running && j.FailedStage != "" {
					msg.TextColor(warn).Role(ui.RoleAlert)
				}
			}
			if a.problem != "" && a.problem != j.Message || a.msg != "" || a.busy != "" && !a.running {
				a.feedback(c)
			}
		})
		card().Children(func() {
			if j.complete() {
				title(c, fmt.Sprintf("%s · %d 个不同提交", refCount(j.Manifest.Refs), j.CommitCount))
			} else {
				sectionTitle(c, glyphList, "本次发布清单")
				hint(c, refCount(j.Manifest.Refs))
			}
			if validAddress(j.Manifest.URL, svnAddress) {
				hint(c, fmt.Sprintf("SVN 来源 · r%d", j.Manifest.Revision))
				code(c, j.Manifest.URL)
			}
			if validAddress(j.Manifest.Remote, gitAddress) {
				hint(c, "Git 仓库")
				code(c, j.Manifest.Remote)
			}
			for _, r := range j.Manifest.Refs {
				if r.Kind == "trunk" {
					ui.Text(c, "目标分支  "+r.Name).FontSize(13).Bold().Selectable()
					break
				}
			}
			if j.complete() {
				ui.Divider(c)
				a.deliveryActions(c, j)
			} else if !a.running && j.ID != "" {
				ui.Divider(c)
				a.recoveryActions(c, j)
			}
		})
	})
	a.resultLog(c, j)
	if len(j.Verified) > 0 {
		a.verifiedRefs(c, j)
	}
}

func (a *app) deliveryActions(c *ui.Context, j job) {
	ui.Row(c).Gap(8).Wrap().Children(func() {
		if webURL(j.Manifest.Web) {
			primary(c, "打开远端仓库", false, func() {
				c.OpenURLThen(j.Manifest.Web, func(err error) {
					if err != nil {
						a.problem = err.Error()
					}
				})
			})
		}
		if command := j.Manifest.cloneCommand(); command != "" {
			a.copy(c, "复制克隆命令（PowerShell）", command)
		}
		if validAddress(j.Manifest.Remote, gitAddress) {
			a.copy(c, "复制克隆地址", j.Manifest.Remote)
		}
	})
}

func (a *app) recoveryActions(c *ui.Context, j job) {
	switch {
	case j.Stage == "remote_verify":
		hint(c, "仅重新读取远端引用，不会重复推送。")
	case j.Stage == "push" || j.FailedStage == "push":
		hint(c, "重试时会先检查远端，只推送仍需发布的引用。")
	case j.FailedStage == "verify":
		hint(c, "本地核验未通过。请先查看差异，再重新转换并校验。")
	}
	ui.Row(c).Gap(8).Wrap().Children(func() {
		if j.FailedStage == "verify" {
			primary(c, "查看差异", a.busy != "", func() { a.logOpen = true })
			ui.Button(c, j.retryLabel()).Disabled(a.busy != "").OnClick(func() { a.execute(true) })
		} else {
			primary(c, j.retryLabel(), a.busy != "", func() { a.execute(true) })
		}
		ui.Button(c, "刷新任务状态").Disabled(a.busy != "").OnClick(func() { a.loadJob(j.ID) })
		if !j.PublicationStarted && j.Stage == "failed" {
			ui.Button(c, "修改清单后新建任务").Disabled(a.busy != "").OnClick(a.revise)
		}
		if (a.problem == "" || a.problem == j.Message) && j.FailedStage != "" {
			ui.Button(c, "工具诊断").Disabled(a.busy != "").OnClick(a.diagnose)
		}
	})
	if j.Stage != "remote_verify" && len(j.Verified) == 0 {
		ui.Collapsible(c, "更新 SVN 凭据", &a.svnAuth.open, func() { a.authView(c, true, &a.svnAuth, &a.job.Manifest.SVNID, true) })
	}
	ui.Collapsible(c, "更新 Git 凭据", &a.gitAuth.open, func() { a.authView(c, false, &a.gitAuth, &a.job.Manifest.GitID, true) })
}

func (a *app) verifiedRefs(c *ui.Context, j job) {
	panel(c).Children(func() {
		if j.complete() {
			sectionTitle(c, glyphCheck, "已交付的引用")
		} else {
			sectionTitle(c, glyphBranch, "已核验的本地引用")
		}
		for i, r := range j.Verified {
			if i > 0 {
				ui.Divider(c)
			}
			ui.Column(c.Key(r.Full)).MinWidth(0).Gap(4).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
					ui.Text(c, r.Full).MinWidth(0).Grow(1).Font("Consolas").Bold().Selectable()
					a.copy(c, "复制提交 ID", r.Commit)
				})
				hint(c, fmt.Sprintf("%d 个迁入文件 · %d 条 SVN 修订", r.Files, r.Revisions))
				code(c, r.Commit)
				if r.Commit != r.OID {
					code(c, "对象  "+r.OID)
				}
			})
		}
		if len(j.Extra) > 0 {
			ui.Divider(c)
			title(c, "远端其他分支和标签")
			for _, r := range j.Extra {
				code(c, r)
			}
		}
	})
}

func (a *app) resultLog(c *ui.Context, j job) {
	ui.Collapsible(c, "阶段日志与任务详情", &a.logOpen, func() {
		panel(c).Children(func() {
			if j.FailedStage != "" {
				hint(c, "停止阶段 · "+stageTitle(j.FailedStage))
			}
			if j.Message != "" {
				code(c, safeDiagnostic(j.Message))
			}
			if a.problem != "" && a.problem != j.Message {
				code(c, safeDiagnostic(a.problem))
			}
			if j.ID != "" {
				hint(c, "任务 "+j.ID)
			}
			if j.Workdir != "" {
				code(c, "工作目录  "+j.Workdir)
			}
			if len(j.Manifest.Refs) > 0 {
				title(c, "确认清单")
				for _, r := range j.Manifest.Refs {
					code(c, refKind(r.Kind)+"  "+displaySourcePath(j.Manifest.URL, r.Path)+"  →  "+r.fullRef())
				}
			}
			if len(a.logs) > 0 {
				hint(c, fmt.Sprintf("显示最近 %d 条进度记录", len(a.logs)))
			}
			for _, msg := range a.logs {
				code(c, safeDiagnostic(msg))
			}
		})
	})
}

func (a *app) legacyView(c *ui.Context, j job) {
	var old struct {
		Name, Stage, Status, Error string
		Config, Report             json.RawMessage
	}
	err := json.Unmarshal(j.Legacy, &old)
	panel(c).Children(func() {
		title(c, "旧版任务 · "+safeDiagnostic(old.Name))
		if err != nil {
			ui.Text(c, err.Error()).TextColor(warn)
		}
		hint(c, "此记录展示旧引擎保存的配置与报告。")
		code(c, safeDiagnostic(old.Status+"  "+old.Stage))
		if old.Error != "" {
			ui.Text(c, safeDiagnostic(old.Error)).TextColor(warn).Selectable()
		}
		for _, v := range []struct {
			title string
			data  json.RawMessage
		}{{"迁移报告", old.Report}, {"任务配置", old.Config}} {
			title(c, v.title)
			if len(v.data) == 0 || string(v.data) == "null" {
				hint(c, "此任务未保存"+v.title)
				continue
			}
			code(c, legacyJSON(v.data))
		}
	})
}
