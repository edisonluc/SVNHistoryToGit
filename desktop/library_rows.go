package main

import "github.com/egoist/mygo/ui"

func recordRow(c *ui.Context, key, label, title, subtitle string, icon *ui.SVG, active bool, onClick func()) {
	t := c.Theme()
	row := ui.ButtonBase(c.Key(key)).Label(label).AccessSelected(active).Cursor(ui.CursorPointer).
		FillWidth().Height(46).Radius(8).Padding(0, 9).Gap(9).Justify(ui.Start).AlignItems(ui.Center).OnClick(onClick)
	if subtitle != "" {
		row.Tooltip(title + "\n" + subtitle)
	}
	color := t.TextMuted
	if active {
		row.Background(t.SurfacePressed)
		color = t.Accent
	} else if row.Hovered() {
		row.Background(t.SurfaceHover)
	}
	row.Children(func() {
		ui.Icon(c, icon).Size(16, 16).Shrink(0).TextColor(color)
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, title).MinWidth(0).FillWidth().SingleLine().FontSize(13).FontWeight(500).TextColor(t.Text)
			if subtitle != "" {
				ui.Text(c, subtitle).MinWidth(0).FillWidth().SingleLine().FontSize(12).TextColor(t.TextMuted)
			}
		})
	})
}

func libraryDetailHeader(c *ui.Context, heading, caption string) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(4).Children(func() {
		ui.Text(c, heading).FontSize(18).FontWeight(600).TextColor(c.Theme().Text)
		if caption != "" {
			hint(c, caption)
		}
	})
}

func libraryGroup(c *ui.Context, name string, icon *ui.SVG, build func()) {
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		sectionTitle(c, icon, name)
		sheet(c).FillWidth().Clip().Children(build)
	})
}

func librarySetting(c *ui.Context, name, description string, last bool, control func()) {
	t := c.Theme()
	// Wrap according to the detail pane, which can be narrower than half the window.
	row := ui.Row(c).FillWidth().Wrap().GapX(14).GapY(6).AlignItems(ui.Center).Padding(10, 14)
	if !last {
		row.BorderWidth(0, 0, 1, 0).BorderColor(t.Border)
	}
	row.Children(func() {
		ui.Column(c).Basis(140).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, name).FontSize(13).FontWeight(500).TextColor(t.Text).Selectable()
			if description != "" {
				hint(c, description)
			}
		})
		if control != nil {
			ui.Row(c).Basis(210).Grow(2).MinWidth(0).AlignItems(ui.Center).Children(control)
		}
	})
}

func libraryInput(c *ui.Context, label string, value *string, placeholder string) ui.Element {
	return input(c, label, value, placeholder).Height(32).FontSize(13)
}

func libraryEmpty(c *ui.Context, icon *ui.SVG, title, message string) {
	ui.Column(c).FillWidth().Padding(10, 0).Gap(10).AlignItems(ui.Start).Children(func() {
		ui.Box(c).Size(40, 40).Radius(11).Background(tint).Center().Children(func() {
			ui.Icon(c, icon).Size(21, 21).TextColor(c.Theme().Accent)
		})
		libraryDetailHeader(c, title, message)
	})
}

func libraryTool(c *ui.Context, name string, icon *ui.SVG, onClick func()) {
	t := c.Theme()
	b := ui.ButtonBase(c.Key(name)).Label(name).Tooltip(name).Cursor(ui.CursorPointer).
		Size(28, 28).Radius(7).OnClick(onClick)
	if b.Hovered() {
		b.Background(t.SurfaceHover)
	}
	b.Children(func() { ui.Icon(c, icon).Size(16, 16).TextColor(t.Text) })
}

func librarySearch(c *ui.Context, label string, query *string, actions func()) {
	ui.Row(c).FillWidth().Gap(3).AlignItems(ui.Center).Children(func() {
		ui.SearchField(c.Key("search"), query).Label(label).Placeholder(label).MinWidth(0).Grow(1).Height(30)
		actions()
	})
}

func libraryBack(c *ui.Context, back func()) {
	b := ui.ButtonBase(c).Label("返回列表").OnClick(back).Cursor(ui.CursorPointer).
		AlignSelf(ui.Start).Height(28).Radius(7).Padding(0, 8).Gap(6)
	if b.Hovered() {
		b.Background(c.Theme().SurfaceHover)
	}
	b.Children(func() {
		ui.Icon(c, glyphBack).Size(15, 15).TextColor(muted)
		ui.Text(c, "返回列表").FontSize(13)
	})
}
