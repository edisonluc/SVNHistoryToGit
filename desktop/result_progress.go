package main

import "github.com/egoist/mygo/ui"

var migrationPhases = [...]struct{ id, title string }{
	{"convert", "转换 SVN 历史"},
	{"verify", "核验历史与文件"},
	{"push", "推送 Git 引用"},
	{"remote_verify", "核对远端引用"},
}

func resultTitle(j job, running bool) string {
	if running {
		switch j.Stage {
		case "remote_verify":
			return "正在核对远端引用"
		case "failed":
			return "正在准备重试"
		}
	} else if !j.complete() && j.Stage != "" && j.Stage != "failed" && j.Stage != "remote_verify" {
		return "任务待恢复"
	}
	return stageTitle(j.Stage)
}

// History summaries omit failed_stage. Never infer a failed phase from the
// translated message or present an unacknowledged push as delivered.
func (j job) phaseIndex() int {
	if j.complete() {
		return len(migrationPhases)
	}
	phase := j.Stage
	if phase == "failed" {
		phase = j.FailedStage
	}
	for i, p := range migrationPhases {
		if p.id == phase {
			return i
		}
	}
	return -1
}

func resultTimeline(c *ui.Context, j job, running bool) {
	current := j.phaseIndex()
	ui.Column(c).FillWidth().Children(func() {
		for i, phase := range migrationPhases {
			status, color := "等待中", muted
			switch {
			case i < current:
				status, color = "已完成", theme.Success
			case i == current && running && j.Stage == "failed":
				status, color = "待重试", muted
			case i == current && running:
				status, color = "进行中", inProgress
			case i == current && phase.id == "remote_verify":
				status, color = "待核对", theme.Warning
			case i == current && j.Stage == "failed":
				status, color = "已停止", warn
			case i == current:
				status, color = "待恢复", theme.Warning
			}
			ui.Row(c.Key(phase.id)).FillWidth().Height(34).Gap(10).AlignItems(ui.Center).Children(func() {
				phaseMarker(c, i, current, color)
				ui.Text(c, phase.title).FontSize(13).TextColor(ink)
				ui.Spacer(c)
				ui.Text(c, status).FontSize(12).TextColor(color)
			})
		}
	})
}

func phaseMarker(c *ui.Context, i, current int, color ui.Color) {
	ui.Column(c).Width(18).AlignItems(ui.Center).Children(func() {
		if segment := ui.Box(c).Size(1, 8); i > 0 {
			segment.Background(line)
		}
		marker := ui.Box(c).Size(18, 18).Center()
		if i < current {
			marker.Radius(9).Background(successTint)
		}
		marker.Children(func() {
			switch {
			case i < current:
				ui.Icon(c, glyphCheck).Size(13, 13).TextColor(color)
			case i == current:
				ui.Box(c).Size(9, 9).Radius(5).Background(color)
			default:
				ui.Box(c).Size(9, 9).Radius(5).Border(1, muted)
			}
		})
		if segment := ui.Box(c).Size(1, 8); i < len(migrationPhases)-1 {
			segment.Background(line)
		}
	})
}
