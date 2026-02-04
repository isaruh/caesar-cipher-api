package service

func Encrypt(text string, shift int) string {
	result := []rune{}

	for _, char := range text {
		if char >= 'a' && char <= 'z' {
			res := (char-'a'+rune(shift)+26)%26
			result = append(result, res + 'a')
		} else if char >= 'A' && char <= 'Z' {
			res := (char-'A'+rune(shift)+26)%26
			result = append(result, res + 'A')
		} else {
			result = append(result, char)
		}
	}

	return string(result)
}

func Decrypt(text string, shift int) string {
	result := []rune{}
	shift = -shift

	for _, char := range text {
		if char >= 'a' && char <= 'z' {
			res := (char-'a'+rune(shift)+26)%26
			result = append(result, res + 'a')
		} else if char >= 'A' && char <= 'Z' {
			res := (char-'A'+rune(shift)+26)%26
			result = append(result, res + 'A')
		} else {
			result = append(result, char)
		}
	}

	return string(result)
}