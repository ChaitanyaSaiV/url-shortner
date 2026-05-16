package shortcode

func isValid(code string) bool {
	if len(code) < 4 && len(code) > 10 {
		return false
	}

	for _, r := range code {
		isDigit := r >= '0' && r <= 9
		isChar := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		if !isDigit && !isChar {
			return false
		}
	}

	return true
}
