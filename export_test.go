package mygoui

func BaseTokens(isDark bool) Tokens {
	if isDark {
		return dark
	}
	return light
}
