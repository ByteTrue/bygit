package desktop

import "github.com/egoist/mygo"

// System adapts MyGo's desktop settings to the application controller.
type System struct{}

func (System) Locale() string  { return mygo.App.Locale() }
func (System) DarkTheme() bool { return mygo.Theme.IsDark() }
