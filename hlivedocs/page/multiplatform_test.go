package page

import (
	"os"
	"strings"
	"testing"
)

// The guide shows the code of examples/tips, so a change to one has to be made to the other.
func TestMultiPlatformExample(t *testing.T) {
	read := func(file string) string {
		data, err := os.ReadFile("../examples/tips/" + file)
		if err != nil {
			t.Fatal(err)
		}

		return string(data)
	}

	for _, test := range []struct{ code, file string }{
		{multiPage, "calculator/page.go"},
		{multiCalculator, "calculator/calculator.go"},
		{multiCSS, "calculator/assets/app.css"},
		{multiWebMain, "web/main.go"},
		{multiWebCSS, "calculator/assets/web.css"},
		{multiMain, "main.go"},
		{multiMenu, "menu.go"},
		{multiDarwinCSS, "calculator/assets/darwin.css"},
		{multiWindowsCSS, "calculator/assets/windows.css"},
		{multiLinuxCSS, "calculator/assets/linux.css"},
		{multiIOSCSS, "calculator/assets/ios.css"},
		{multiAndroidCSS, "calculator/assets/android.css"},
		{multiBuildTaskfile, "build/Taskfile.yml"},
		{multiTaskfile, "Taskfile.yml"},
		{multiWailsYAML, "wails.yaml"},
	} {
		if strings.TrimSpace(read(test.file)) != test.code {
			t.Errorf("the guide's code is different from examples/tips/%s", test.file)
		}
	}

	// These are changes to files that Wails makes
	const res = "build/android/app/src/main/res/"

	for file, code := range map[string]string{
		"build/android/app/build.gradle": `applicationId = "com.example.tips"`,
		res + "values/strings.xml":       `<string name="app_name">Tips</string>`,
		res + "values/themes.xml":        multiAndroidTheme,
		res + "layout/activity_main.xml": multiAndroidLayout,
	} {
		for line := range strings.Lines(code) {
			if !strings.Contains(read(file), strings.TrimSpace(line)) {
				t.Errorf("examples/tips/%s doesn't have %s", file, line)
			}
		}
	}
}
