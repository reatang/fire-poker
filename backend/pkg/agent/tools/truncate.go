package tools

// truncateText keeps the first maxChars characters (runes, not bytes) of s and appends "..." when anything was cut.
func truncateText(s string, maxChars int) string {
	// The byte length is never smaller than the rune count, so short strings skip the conversion.
	if len(s) <= maxChars {
		return s
	}
	runes := []rune(s)
	if len(runes) <= maxChars {
		return s
	}
	return string(runes[:maxChars]) + "..."
}
