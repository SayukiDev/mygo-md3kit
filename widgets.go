// Package md3kit is the Material Design 3 kit the apps share on top of
// MyGo's native UI (mygo/ui) and Mayu: the type scale and motion of a
// settings window, its banner, cards, setting rows and sidebar items, Mayu's
// controls with the motion between their states, a few icons, and a theme
// that is made once for a seed color and an appearance.
//
// It draws with mygo/ui and nothing else: it knows nothing of OpenVR or of
// where a view ends up, and imports no VR package. What talks to SteamVR is
// another module, mygo-ovrkit.
package md3kit

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/harukizmoe/mayu/components"
	"github.com/harukizmoe/mayu/theme"
)

// The window's type scale, a step under Material's defaults: a settings
// window is read up close and holds a lot.
const (
	SizePageTitle = 24
	SizeTitle     = 15
	SizeBody      = 13
	SizeSmall     = 12
)

// The sidebar: its widths folded and unfolded, and what centers an item's
// icon in the folded one.
const (
	SidebarWide   = 200
	SidebarNarrow = 60
	SidebarPad    = 10
	NavIcon       = 18
	navIconPad    = (SidebarNarrow - 2*SidebarPad - NavIcon) / 2
)

// How the window moves, after Material's motion: colors change quickly,
// what appears comes up into its place, and what is pressed gives a little.
var (
	MotionColor = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}
	MotionPress = ui.Snappy

	// BlockMotion is for the banner and the cards of a page: they change
	// colors smoothly, make room for one another, and one that appears
	// while its page shows opens up from nothing.
	BlockMotion = ui.ElementTransition{
		Duration: 220 * time.Millisecond,
		Ease:     ui.EaseInOut,
		Position: true,
		Colors:   true,
		Enter:    &ui.Motion{Collapse: true},
		Exit:     &ui.Motion{Collapse: true},
	}
	// PageMotion brings a page in as it is chosen.
	PageMotion = ui.ElementTransition{
		Duration:     260 * time.Millisecond,
		Ease:         ui.EaseOut,
		ExitDuration: -1,
		Enter:        &ui.Motion{Y: 14},
	}
)

// PressPose is how far a pressed control gives.
func PressPose(pressed bool) ui.Pose {
	if pressed {
		return ui.Pose{Scale: 0.97}
	}
	return ui.Pose{}
}

type BannerKind int

const (
	BannerInfo BannerKind = iota
	BannerSuccess
	BannerWarning
	BannerError
)

// Banner is the notice at the top of a page: what state the app is in and
// what to do about it.
func Banner(c *ui.Context, t *theme.Theme, kind BannerKind, title, body string) {
	bg, fg, icon, accent := t.Scheme.SecondaryContainer, t.Scheme.OnSecondaryContainer, IconInfo, t.Scheme.Primary
	switch kind {
	case BannerSuccess:
		icon = IconCheck
	case BannerWarning:
		bg, fg, icon, accent = t.Scheme.TertiaryContainer, t.Scheme.OnTertiaryContainer, IconWarning, t.Scheme.Tertiary
	case BannerError:
		bg, fg, icon, accent = t.Scheme.ErrorContainer, t.Scheme.OnErrorContainer, IconWarning, t.Scheme.Error
	}

	ui.Row(c).FillWidth().Padding(12, 16).Gap(12).AlignItems(ui.Start).
		Radius(theme.CornerMedium).Background(bg).Border(1, t.Scheme.OutlineVariant).
		Transition(BlockMotion).Children(func() {
		ui.Icon(c, icon).Size(20, 20).Shrink(0).TextColor(accent).ContentTransition(ui.ContentTransition{})
		ui.Column(c).Grow(1).Gap(4).Children(func() {
			ui.Text(c, title).FontSize(SizeTitle).FontWeight(600).TextColor(fg)
			if body != "" {
				ui.Text(c, body).FontSize(SizeBody).TextColor(fg)
			}
		})
	})
}

// Card is a section of a page: an icon, a title and a description over
// whatever body builds.
func Card(c *ui.Context, t *theme.Theme, icon *ui.SVG, title, desc string, body func()) {
	ui.Row(c).FillWidth().Padding(16, 18).Gap(14).AlignItems(ui.Start).
		Radius(theme.CornerMedium).Background(t.Scheme.SurfaceContainerLow).
		Transition(BlockMotion).Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(20, 20).Shrink(0).TextColor(t.Scheme.OnSurfaceVariant)
		}
		ui.Column(c).Grow(1).Gap(6).Children(func() {
			ui.Text(c, title).FontSize(SizeTitle).FontWeight(600).TextColor(t.Scheme.OnSurface)
			if desc != "" {
				ui.Text(c, desc).FontSize(SizeBody).TextColor(t.Scheme.OnSurface)
			}
			if body != nil {
				body()
			}
		})
	})
}

// Meta is the small print of a card.
func Meta(c *ui.Context, t *theme.Theme, text string) {
	ui.Text(c, text).FontSize(SizeSmall).TextColor(t.Scheme.OnSurfaceVariant)
}

// SettingRow is one setting: what it is and what it does on the left, its
// control on the right.
func SettingRow(c *ui.Context, t *theme.Theme, title, desc string, control func()) {
	ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Center).Padding(2, 0).Children(func() {
		ui.Column(c).Grow(1).Gap(1).Children(func() {
			ui.Text(c, title).FontSize(SizeBody).TextColor(t.Scheme.OnSurface)
			if desc != "" {
				ui.Text(c, desc).FontSize(SizeSmall).TextColor(t.Scheme.OnSurfaceVariant)
			}
		})
		ui.Box(c).Shrink(0).Children(control)
	})
}

// NavItem is one destination of the sidebar: a pill when it is the page
// shown. open is how far the sidebar is unfolded, from 0, where the item
// shows its icon alone, to 1: the icon stays where it is on the way, and the
// label fades in beside it.
func NavItem(c *ui.Context, t *theme.Theme, icon *ui.SVG, label string, selected bool, open float32) bool {
	bg, fg := ui.Transparent, t.Scheme.OnSurfaceVariant
	if selected {
		bg, fg = t.Scheme.SecondaryContainer, t.Scheme.OnSecondaryContainer
	}
	// The padding centers the icon in the folded sidebar.
	b := ui.ButtonBase(c).FillWidth().Height(40).Shrink(0).Radius(20).Gap(12).
		AlignItems(ui.Center).Justify(ui.Start).Padding(0, navIconPad).Clip().Label(label)
	bg = components.ApplyStateLayer(bg, fg, b.Hovered(), b.Focused(), b.Pressed())
	b.Background(b.AnimateColor("bg", bg, MotionColor)).TextColor(b.AnimateColor("fg", fg, MotionColor))
	b.AnimatePose(PressPose(b.Pressed()), MotionPress)
	b.Children(func() {
		ui.Icon(c, icon).Size(NavIcon, NavIcon).Shrink(0)
		if open > 0.02 {
			weight := 400
			if selected {
				weight = 600
			}
			ui.Text(c, label).FontSize(SizeBody).FontWeight(weight).SingleLine().Shrink(0).Opacity(open)
		}
	})
	return b.Clicked()
}
