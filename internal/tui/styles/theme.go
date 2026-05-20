// Package styles defines TUI themes and reusable lipgloss styles.
// Palette values mirror the CSS custom properties in docs/tui-design.html.
package styles

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Theme bundles raw colors and pre-built styles for one visual mode.
// Pre-built styles let View() avoid rebuilding on every frame.
type Theme struct {
	Name string

	// Raw palette (verbatim from the design CSS).
	Bg, BgElev, BgSunk       color.Color
	Fg, FgDim, FgMute        color.Color
	Border, BorderStrong     color.Color
	Accent, Accent2, Accent3 color.Color
	Accent4                  color.Color
	OK, Warn, Err            color.Color
	SelectedBg, SelectedFg   color.Color

	// Pre-built styles.
	TitleBar        lipgloss.Style
	BrandTitle      lipgloss.Style
	TabActive       lipgloss.Style
	TabIdle         lipgloss.Style
	TabNumActive    lipgloss.Style
	TabNumIdle      lipgloss.Style
	Panel           lipgloss.Style
	PanelHeader     lipgloss.Style
	PanelBadge      lipgloss.Style
	TableHead       lipgloss.Style
	TableCell       lipgloss.Style
	TableRowSel     lipgloss.Style
	PillAccent      lipgloss.Style
	PillWarn        lipgloss.Style
	PillOK          lipgloss.Style
	PillErr         lipgloss.Style
	PillMuted       lipgloss.Style
	Chip            lipgloss.Style
	Input           lipgloss.Style
	InputFocus      lipgloss.Style
	BtnDefault      lipgloss.Style
	BtnPrimary      lipgloss.Style
	BtnDanger       lipgloss.Style
	Kbd             lipgloss.Style
	KbdHint         lipgloss.Style
	StatusBar       lipgloss.Style
	StatusBarKey    lipgloss.Style
	Toast           lipgloss.Style
	ToastOK         lipgloss.Style
	ToastErr        lipgloss.Style
	Modal           lipgloss.Style
	ModalTitle      lipgloss.Style
	Drawer          lipgloss.Style
	Spinner         lipgloss.Style
	Card            lipgloss.Style
	CardSelected    lipgloss.Style
	Muted           lipgloss.Style
	Dim             lipgloss.Style
	Foreground      lipgloss.Style
	AccentText      lipgloss.Style
	OKText          lipgloss.Style
	WarnText        lipgloss.Style
	ErrText         lipgloss.Style
}

// Names lists the themes in cycle order.
func Names() []string { return []string{"charm", "slate", "phosphor"} }

// ByName returns the named theme or (zero, false) if unknown.
func ByName(name string) (Theme, bool) {
	switch name {
	case "charm", "":
		return NewCharmTheme(), true
	case "slate":
		return NewSlateTheme(), true
	case "phosphor":
		return NewPhosphorTheme(), true
	}
	return Theme{}, false
}

// Next returns the next theme in cycle order.
func Next(name string) string {
	all := Names()
	for i, n := range all {
		if n == name {
			return all[(i+1)%len(all)]
		}
	}
	return all[0]
}

// build constructs Theme styles from a palette. The three NewXxxTheme
// functions populate raw fields and then call this to fill style fields.
func (t Theme) build() Theme {
	t.TitleBar = lipgloss.NewStyle().
		Foreground(t.FgDim).
		Background(t.BgElev).
		Padding(0, 1)

	t.BrandTitle = lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	t.TabActive = lipgloss.NewStyle().
		Foreground(t.Fg).
		Background(t.BgElev).
		Padding(0, 2).
		Bold(true)

	t.TabIdle = lipgloss.NewStyle().
		Foreground(t.FgDim).
		Padding(0, 2)

	t.TabNumActive = lipgloss.NewStyle().
		Foreground(t.Bg).
		Background(t.Accent).
		Padding(0, 1).
		Bold(true)

	t.TabNumIdle = lipgloss.NewStyle().
		Foreground(t.FgMute).
		Background(t.BgElev).
		Padding(0, 1)

	t.Panel = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Border).
		Padding(0, 1)

	t.PanelHeader = lipgloss.NewStyle().
		Foreground(t.FgDim).
		Bold(true)

	t.PanelBadge = lipgloss.NewStyle().
		Foreground(t.Accent).
		Background(t.BgSunk).
		Padding(0, 1)

	t.TableHead = lipgloss.NewStyle().
		Foreground(t.FgMute).
		Bold(true)

	t.TableCell = lipgloss.NewStyle().
		Foreground(t.FgDim)

	t.TableRowSel = lipgloss.NewStyle().
		Foreground(t.SelectedFg).
		Background(t.SelectedBg).
		Bold(true)

	t.PillAccent = lipgloss.NewStyle().
		Foreground(t.Accent).
		Border(lipgloss.NormalBorder(), false, true, false, true).
		BorderForeground(t.Accent).
		Padding(0, 1)

	t.PillWarn = lipgloss.NewStyle().
		Foreground(t.Warn).
		Border(lipgloss.NormalBorder(), false, true, false, true).
		BorderForeground(t.Warn).
		Padding(0, 1)

	t.PillOK = lipgloss.NewStyle().
		Foreground(t.OK).
		Border(lipgloss.NormalBorder(), false, true, false, true).
		BorderForeground(t.OK).
		Padding(0, 1)

	t.PillErr = lipgloss.NewStyle().
		Foreground(t.Err).
		Border(lipgloss.NormalBorder(), false, true, false, true).
		BorderForeground(t.Err).
		Padding(0, 1)

	t.PillMuted = lipgloss.NewStyle().
		Foreground(t.FgMute).
		Border(lipgloss.NormalBorder(), false, true, false, true).
		BorderForeground(t.Border).
		Padding(0, 1)

	t.Chip = lipgloss.NewStyle().
		Foreground(t.FgDim).
		Background(t.BgSunk).
		Padding(0, 1)

	t.Input = lipgloss.NewStyle().
		Foreground(t.Fg).
		Background(t.BgSunk).
		Border(lipgloss.NormalBorder()).
		BorderForeground(t.Border).
		Padding(0, 1)

	t.InputFocus = lipgloss.NewStyle().
		Foreground(t.Fg).
		Background(t.BgSunk).
		Border(lipgloss.NormalBorder()).
		BorderForeground(t.Accent).
		Padding(0, 1)

	t.BtnDefault = lipgloss.NewStyle().
		Foreground(t.FgDim).
		Background(t.BgElev).
		Padding(0, 2)

	t.BtnPrimary = lipgloss.NewStyle().
		Foreground(t.Bg).
		Background(t.Accent).
		Padding(0, 2).
		Bold(true)

	t.BtnDanger = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#ffffff")).
		Background(t.Err).
		Padding(0, 2).
		Bold(true)

	t.Kbd = lipgloss.NewStyle().
		Foreground(t.Accent).
		Background(t.BgSunk).
		Bold(true).
		Padding(0, 1)

	t.KbdHint = lipgloss.NewStyle().
		Foreground(t.FgMute)

	t.StatusBar = lipgloss.NewStyle().
		Foreground(t.FgMute).
		Background(t.BgElev).
		Padding(0, 1)

	t.StatusBarKey = lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	t.Toast = lipgloss.NewStyle().
		Foreground(t.FgDim).
		Background(t.BgElev).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Border).
		Padding(0, 1)

	t.ToastOK = t.Toast.
		BorderForeground(t.OK).
		Foreground(t.OK)

	t.ToastErr = t.Toast.
		BorderForeground(t.Err).
		Foreground(t.Err)

	t.Modal = lipgloss.NewStyle().
		Foreground(t.Fg).
		Background(t.BgElev).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.BorderStrong).
		Padding(1, 2)

	t.ModalTitle = lipgloss.NewStyle().
		Foreground(t.Fg).
		Bold(true)

	t.Drawer = lipgloss.NewStyle().
		Foreground(t.Fg).
		Background(t.BgElev).
		Border(lipgloss.NormalBorder(), true, false, false, false).
		BorderForeground(t.Accent).
		Padding(1, 2)

	t.Spinner = lipgloss.NewStyle().
		Foreground(t.Accent)

	t.Card = lipgloss.NewStyle().
		Foreground(t.FgDim).
		Background(t.BgElev).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Border).
		Padding(0, 1)

	t.CardSelected = lipgloss.NewStyle().
		Foreground(t.Fg).
		Background(t.BgElev).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Accent).
		Padding(0, 1).
		Bold(true)

	t.Muted = lipgloss.NewStyle().Foreground(t.FgMute)
	t.Dim = lipgloss.NewStyle().Foreground(t.FgDim)
	t.Foreground = lipgloss.NewStyle().Foreground(t.Fg)
	t.AccentText = lipgloss.NewStyle().Foreground(t.Accent).Bold(true)
	t.OKText = lipgloss.NewStyle().Foreground(t.OK)
	t.WarnText = lipgloss.NewStyle().Foreground(t.Warn)
	t.ErrText = lipgloss.NewStyle().Foreground(t.Err)

	return t
}

func hex(s string) color.Color { return lipgloss.Color(s) }

// NewCharmTheme returns the default charm palette (dark purple + hot pink).
// Hex values mirror docs/tui-design.html body[data-theme="charm"].
func NewCharmTheme() Theme {
	t := Theme{
		Name:         "charm",
		Bg:           hex("#1a1225"),
		BgElev:       hex("#241733"),
		BgSunk:       hex("#120a1c"),
		Fg:           hex("#e8def5"),
		FgDim:        hex("#a89bc4"),
		FgMute:       hex("#6b5f85"),
		Border:       hex("#3a2b52"),
		BorderStrong: hex("#5e448a"),
		Accent:       hex("#ff5fb3"),
		Accent2:      hex("#a78bfa"),
		Accent3:      hex("#5eead4"),
		Accent4:      hex("#fbbf24"),
		OK:           hex("#86efac"),
		Warn:         hex("#fbbf24"),
		Err:          hex("#f87171"),
		SelectedBg:   hex("#3a1f5a"),
		SelectedFg:   hex("#ffffff"),
	}
	return t.build()
}

// NewSlateTheme returns the slate palette (lazygit/k9s vibe — teal accents).
func NewSlateTheme() Theme {
	t := Theme{
		Name:         "slate",
		Bg:           hex("#131a22"),
		BgElev:       hex("#1a232d"),
		BgSunk:       hex("#0c1117"),
		Fg:           hex("#d6dde5"),
		FgDim:        hex("#8b99aa"),
		FgMute:       hex("#54616f"),
		Border:       hex("#2a3442"),
		BorderStrong: hex("#475569"),
		Accent:       hex("#06b6a4"),
		Accent2:      hex("#f59e0b"),
		Accent3:      hex("#7dd3fc"),
		Accent4:      hex("#fb7185"),
		OK:           hex("#34d399"),
		Warn:         hex("#f59e0b"),
		Err:          hex("#f87171"),
		SelectedBg:   hex("#1e3a44"),
		SelectedFg:   hex("#ffffff"),
	}
	return t.build()
}

// NewPhosphorTheme returns the phosphor palette (retro CRT green-on-black).
func NewPhosphorTheme() Theme {
	t := Theme{
		Name:         "phosphor",
		Bg:           hex("#040804"),
		BgElev:       hex("#081208"),
		BgSunk:       hex("#020402"),
		Fg:           hex("#aaff9e"),
		FgDim:        hex("#5fb256"),
		FgMute:       hex("#2d6428"),
		Border:       hex("#1d3d1a"),
		BorderStrong: hex("#4ea04a"),
		Accent:       hex("#9dff5e"),
		Accent2:      hex("#ffbf3d"),
		Accent3:      hex("#3dffc9"),
		Accent4:      hex("#ff7a5e"),
		OK:           hex("#9dff5e"),
		Warn:         hex("#ffbf3d"),
		Err:          hex("#ff5e5e"),
		SelectedBg:   hex("#1a3818"),
		SelectedFg:   hex("#d3ffcb"),
	}
	return t.build()
}
