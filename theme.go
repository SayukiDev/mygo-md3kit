package md3kit

import (
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/harukizmoe/mayu/theme"
)

// DefaultSeed is the color the themes grow from when the desktop gives no
// accent color, or dynamic color is off.
var DefaultSeed = ui.Hex("#8AB4F8")

var seed atomic.Pointer[ui.Color]

// SetSeed sets the color UseTheme's theme grows from. The app sets it as it
// starts and as the settings or the desktop's accent color change, so a
// view that is drawn without a window, which has no desktop to ask, shows in
// the color the windows do.
func SetSeed(c ui.Color) {
	if c == Seed() {
		return
	}
	seed.Store(&c)
}

// Seed returns the color UseTheme's theme grows from.
func Seed() ui.Color {
	if p := seed.Load(); p != nil {
		return *p
	}
	return DefaultSeed
}

// light says UseTheme's theme is the light one: it is dark until it is told
// otherwise.
var light atomic.Bool

// SetDark sets whether UseTheme's theme is the dark one. The app sets it
// when the theme chosen or the desktop's appearance changes, so a view's
// loop only reads a flag and never asks the desktop itself.
func SetDark(dark bool) { light.Store(!dark) }

// Dark reports whether UseTheme's theme is the dark one.
func Dark() bool { return !light.Load() }

var (
	themeMu   sync.Mutex
	themeSeed ui.Color
	themeDark bool
	themeM3   *theme.Theme
	themeUI   *ui.Theme
)

// UseTheme gives the view the theme grown from Seed, dark or light as Dark
// says, as mayu.Use does, but keeps it: it is made once for a seed and an
// appearance. Growing a scheme takes tens of milliseconds, far more than a
// frame of a view that is drawn again as a pointer moves over it. It is for
// views that draw with the theme's colors themselves and use none of Mayu's
// components, which is all that mayu.Use would add. It is safe to call from
// any goroutine.
func UseTheme(c *ui.Context) *theme.Theme {
	seed, dark := Seed(), Dark()
	themeMu.Lock()
	if themeM3 == nil || themeSeed != seed || themeDark != dark {
		scheme := theme.SchemeFromSeed(seed, dark)
		var density theme.Density
		themeSeed, themeDark = seed, dark
		themeM3 = theme.NewTheme(scheme, density)
		themeUI = &ui.Theme{
			Dark:           dark,
			Background:     scheme.Background,
			Surface:        scheme.SurfaceContainer,
			SurfaceHover:   scheme.SurfaceContainerHigh,
			SurfacePressed: scheme.SurfaceContainerHighest,
			Border:         scheme.OutlineVariant,
			Text:           scheme.OnSurface,
			TextMuted:      scheme.OnSurfaceVariant,
			Accent:         scheme.Primary,
			AccentHover:    scheme.PrimaryContainer,
			AccentPressed:  scheme.PrimaryContainer,
			AccentText:     scheme.OnPrimary,
			Danger:         scheme.Error,
			Warning:        ui.Hex("#FF9800"),
			Success:        ui.Hex("#4CAF50"),
			Selection:      scheme.PrimaryContainer,
			Focus:          scheme.Primary,
			Inverse:        scheme.InverseSurface,
			InverseText:    scheme.InverseOnSurface,
			Radius:         density.ControlHeight() / 2,
			Spacing:        density.SpacingUnit(),
			FontSize:       density.BaseFontSize(),
		}
	}
	t, u := themeM3, themeUI
	themeMu.Unlock()
	c.SetTheme(u)
	return t
}
