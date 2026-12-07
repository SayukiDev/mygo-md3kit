package md3kit

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/harukizmoe/mayu/theme"
)

// The kit's blocks and controls build into a view, and the controls act on
// what they are given.
func TestKitBuilds(t *testing.T) {
	var (
		on      bool
		name    string
		seconds = 5
		choice  int
		clicked int
		themes  []*theme.Theme
	)
	view := func(c *ui.Context) {
		th := UseTheme(c)
		themes = append(themes, th)
		ui.Column(c).Fill().Padding(16).Gap(8).Children(func() {
			Banner(c, th, BannerWarning, "お知らせ", "本文")
			Card(c, th, IconInfo, "カード", "説明", func() {
				Meta(c, th, "小さな文字")
				SettingRow(c, th, "スイッチ", "切り替える", func() { Toggle(c, th, &on) })
				TextField(c, th, &name, "名前", "")
				NumberField(c, th, &seconds, 60, "秒", "待ち時間")
				Segmented(c, th, &choice, "左", "右")
				if FilledButton(c, "実行").Clicked() {
					clicked++
				}
			})
			if NavItem(c, th, IconCheck, "ページ", true, 1) {
				clicked++
			}
		})
	}
	tt := ui.NewTesterWith(view, 480, 640, ui.TesterOptions{Dark: Dark()})
	tt.Frame()
	for _, want := range []string{"お知らせ", "カード", "小さな文字", "スイッチ", "名前", "秒", "右", "実行", "ページ"} {
		if !tt.HasText(want) {
			t.Fatalf("the view does not show %q", want)
		}
	}

	for _, label := range []string{"実行", "ページ", "右"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
	}
	tt.Advance(time.Second)
	if clicked != 2 || choice != 1 {
		t.Fatalf("clicked = %d, choice = %d", clicked, choice)
	}

	// The theme is made once for a seed and an appearance, and anew for
	// another.
	first := themes[0]
	if last := themes[len(themes)-1]; last != first {
		t.Fatal("the theme was made again for the same seed")
	}
	defer SetDark(true)
	SetDark(false)
	tt.Frame()
	if light := themes[len(themes)-1]; light == first || light.Scheme.Background == first.Scheme.Background {
		t.Fatal("the light theme is the dark one")
	}
	defer SetSeed(Seed())
	SetSeed(ui.Hex("#E91E63"))
	tt.Frame()
	if themes[len(themes)-1].Scheme.Primary == first.Scheme.Primary {
		t.Fatal("the theme did not follow the seed")
	}
}

func TestHelpers(t *testing.T) {
	if Unit(-1) != 0 || Unit(2) != 1 || Unit(0.5) != 0.5 {
		t.Fatal("Unit does not clamp to 0..1")
	}
	if Flag(true) != 1 || Flag(false) != 0 {
		t.Fatal("Flag")
	}
	if PressPose(true).Scale >= 1 || PressPose(false) != (ui.Pose{}) {
		t.Fatal("PressPose")
	}
}
