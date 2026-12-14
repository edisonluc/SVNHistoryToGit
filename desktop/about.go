package main

import (
	_ "embed"
	"encoding/json"

	"github.com/egoist/mygo/ui"
	"golang.org/x/mod/semver"
)

//go:embed mygo.json
var packageManifest []byte

var product struct{ Name, Version, Publisher string }

func init() {
	if err := json.Unmarshal(packageManifest, &product); err != nil {
		panic(err)
	}
	if product.Name == "" || product.Publisher == "" || !semver.IsValid("v"+product.Version) {
		panic("mygo.json 缺少有效的名称、作者或版本号")
	}
}

func (a *app) aboutView(c *ui.Context) {
	if !a.aboutOpen {
		return
	}
	ui.DialogBase(c, &a.aboutOpen, func(back, panel ui.Element) {
		styleDialog(c, back, panel, "关于 "+product.Name, 400)
		panel.Children(func() {
			ui.Row(c).FillWidth().Gap(14).AlignItems(ui.Center).Children(func() {
				ui.Image(c, appIconImage).Size(54, 54).Shrink(0)
				ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
					ui.Text(c, product.Name).FontSize(19).FontWeight(600)
					ui.Text(c, "当前版本 v"+product.Version).FontSize(13).TextColor(muted).Selectable()
					ui.Text(c, "作者 "+product.Publisher).FontSize(13).TextColor(muted).Selectable()
				})
			})
			ui.Divider(c)
			ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
				primary(c, "关闭", false, func() { a.aboutOpen = false })
			})
		})
	})
}

func styleDialog(c *ui.Context, back, panel ui.Element, label string, width float32) {
	w, _ := c.Size()
	back.Background(ui.RGBA(0, 0, 0, 0.28))
	panel.Label(label).Width(min(width, w-32)).Padding(18).Gap(14).
		Background(paper).Border(1, line).Radius(14).Shadow(0, 12, 38, 0, ui.RGBA(0, 0, 0, 0.14))
}
