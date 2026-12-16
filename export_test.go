package mygoui

import (
	"github.com/Cyenoch/mygostack/ai"
	"github.com/egoist/mygo/ui"
)

func BaseTokens(isDark bool) Tokens {
	if isDark {
		return dark
	}
	return light
}

func FileDropzoneWithPreview(label string, receive func([]string, error), options FileDropOptions, preview *ui.Signal[[]string]) ui.Element {
	return fileDropzone(label, receive, options, preview)
}

func AIChatThreadWithRowHook(chat *ai.ChatView, options AIChatOptions, onRowMount func(ai.MessageRef)) ui.Element {
	return aiChatThread(chat, options, onRowMount)
}

func CompactAIJSONPreview(raw string) string {
	return compactAIJSONPreview(raw)
}
