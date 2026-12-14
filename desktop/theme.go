package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

var (
	accent      = ui.Hex("#584BC8")
	ink         = ui.Hex("#232329")
	muted       = ui.Hex("#686871")
	line        = ui.Hex("#E8E8EB")
	paper       = ui.Hex("#ffffff")
	canvas      = ui.Hex("#F8F8F8")
	tint        = ui.Hex("#F2F0FD")
	warn        = ui.Hex("#B42318")
	inProgress  = ui.Hex("#D65A21")
	successTint = ui.Hex("#E7F6EF")
	theme       = workspaceTheme()
)

func workspaceTheme() *ui.Theme {
	t := ui.LightTheme().WithAccent(accent)
	t.Background, t.Surface = paper, ui.Hex("#F6F6F8")
	t.SurfaceHover, t.SurfacePressed = ui.Hex("#F0F0F2"), ui.Hex("#EAEAEC")
	t.Text, t.TextMuted, t.Border = ink, muted, line
	t.AccentHover, t.AccentPressed = ui.Hex("#4C3FB2"), ui.Hex("#40369D")
	t.AccentText, t.InactiveAccent = paper, accent
	t.Danger, t.Warning, t.Success = ui.Hex("#DC2626"), ui.Hex("#9B4D18"), ui.Hex("#15734C")
	t.Selection, t.Focus = ui.RGBA(88, 75, 200, 0.16), ui.RGBA(88, 75, 200, 0.55)
	t.Radius, t.FontSize, t.Spacing = 8, 13, 4
	t.ScrollbarWidth = 6
	return t
}

func sheet(c *ui.Context) ui.Element {
	return ui.Column(c).Background(paper).Border(1, line).Radius(12).MinWidth(0).MinHeight(0)
}
func panel(c *ui.Context) ui.Element {
	return sheet(c).Padding(16).Gap(10)
}
func title(c *ui.Context, text string) { ui.Text(c, text).FontSize(15).Bold().TextColor(ink) }
func hint(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(12).TextColor(muted).LineHeight(1.4).Selectable()
}
func sectionTitle(c *ui.Context, icon *ui.SVG, text string) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, icon).Size(17, 17).TextColor(ink)
		title(c, text)
	})
}
func code(c *ui.Context, text string) {
	ui.Text(c, text).Font("Consolas, Microsoft YaHei UI").FontSize(13).TextColor(ink).Selectable()
}
func field(c *ui.Context, label string, value *string, placeholder string) ui.Element {
	ui.Text(c, label).FontSize(13).Bold().TextColor(ink)
	return input(c, label, value, placeholder)
}
func input(c *ui.Context, label string, value *string, placeholder string) ui.Element {
	return ui.TextInput(c.Key(label), value).Label(label).Placeholder(placeholder).FillWidth().MinWidth(0).Background(paper).Height(35)
}
func (a *app) addressField(c *ui.Context, label string, value *string, placeholder string, kind addressType) ui.Element {
	ui.Text(c, label).FontSize(13).Bold().TextColor(ink)
	return a.addressInput(c, label, value, placeholder, kind)
}
func (a *app) addressInput(c *ui.Context, label string, value *string, placeholder string, kind addressType) ui.Element {
	return input(c, label, value, placeholder).OnPaste(func(text string) bool {
		v := strings.TrimSpace(text)
		if !validAddress(v, kind) && (strings.Contains(v, ":") || strings.ContainsAny(v, "@?#")) {
			a.problem = addressHint
			return true
		}
		return false
	})
}
func primary(c *ui.Context, label string, disabled bool, fn func()) {
	ui.PrimaryButton(c, label).Padding(6, 14).MinHeight(33).Cursor(ui.CursorPointer).Disabled(disabled).OnClick(fn)
}
func (a *app) feedback(c *ui.Context) {
	if a.busy != "" {
		ui.Text(c, a.busy+"…").TextColor(accent).Role(ui.RoleStatus)
	} else if a.problem != "" {
		ui.Text(c, safeDiagnostic(a.problem)).Background(ui.Hex("#fff1eb")).TextColor(warn).Padding(10, 14).Radius(7).Role(ui.RoleAlert).Selectable()
		if a.library == "" {
			ui.Row(c).Children(func() { ui.Button(c, "工具诊断").OnClick(a.diagnose) })
		}
	} else if a.msg != "" {
		ui.Text(c, a.msg).TextColor(accent).Role(ui.RoleStatus).Selectable()
	}
}
