package mygoui

import "github.com/egoist/mygo/ui"

func BaseTokens(isDark bool) Tokens {
	if isDark {
		return dark
	}
	return light
}

func FileDropzoneWithPreview(label string, receive func([]string, error), options FileDropOptions, preview *ui.Signal[[]string]) ui.Element {
	return fileDropzone(label, receive, options, preview)
}
