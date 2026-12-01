// Package textguard задаёт общие ограничения для пользовательского текста в карточках.
package textguard

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const StackDescriptionLimit = 200
const MaxCombiningMarks = 3

// Validate проверяет длину, количество строк и декоративные знаки над одной буквой.
// Обычные акценты и emoji разрешены. Текст HTML не исполняется и не разбирается здесь.
func Validate(text string, maxRunes, maxLines int) error {
	if !utf8.ValidString(text) {
		return fmt.Errorf("текст должен быть в UTF-8")
	}
	if utf8.RuneCountInString(text) > maxRunes {
		return fmt.Errorf("максимум %d символов", maxRunes)
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines, marks := 1, 0
	hasBase := false
	for _, r := range text {
		if r == '\n' || r == '\u2028' || r == '\u2029' {
			lines++
			if lines > maxLines {
				if maxLines == 1 {
					return fmt.Errorf("переносы строк в этом поле запрещены")
				}
				return fmt.Errorf("максимум %d строки", maxLines)
			}
			marks = 0
			hasBase = false
			continue
		}
		if unicode.IsControl(r) {
			if r == '\t' && maxLines > 1 {
				marks = 0
				hasBase = false
				continue
			}
			return fmt.Errorf("служебные управляющие символы запрещены")
		}
		if unicode.Is(unicode.M, r) {
			marks++
			if !hasBase || marks > MaxCombiningMarks {
				return fmt.Errorf("слишком много надстрочных или комбинируемых знаков")
			}
			continue
		}
		// Невидимый соединитель emoji не даёт обойти счётчик надстрочных знаков.
		if unicode.Is(unicode.Cf, r) {
			continue
		}
		marks = 0
		hasBase = !unicode.IsSpace(r)
	}
	return nil
}

// Rule подключает те же проверки к существующим правилам ozzo-validation.
func Rule(maxRunes, maxLines int) func(any) error {
	return func(value any) error {
		text, ok := value.(string)
		if !ok {
			return fmt.Errorf("ожидается строка")
		}
		return Validate(text, maxRunes, maxLines)
	}
}

// Display ограничивает только ответ API для старых записей. Исходные данные в БД не меняются.
// Вызывается при JSON-сериализации карточек; сообщения чатов с кодом не обрезаются.
func Display(text string, maxRunes, maxLines int) string {
	text = strings.ToValidUTF8(strings.ReplaceAll(text, "\r\n", "\n"), "")
	out := make([]rune, 0, min(len(text), maxRunes))
	lines, marks := 1, 0
	hasBase := false
	truncated := false
	for _, r := range text {
		if r == '\n' || r == '\r' || r == '\u2028' || r == '\u2029' {
			marks = 0
			hasBase = false
			if maxLines == 1 {
				r = ' '
			} else {
				if lines >= maxLines {
					truncated = true
					break
				}
				lines++
				r = '\n'
			}
		}
		if r == '\t' && maxLines == 1 {
			r = ' '
		}
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			continue
		}
		if unicode.Is(unicode.M, r) {
			marks++
			if !hasBase || marks > MaxCombiningMarks {
				continue
			}
		} else if !unicode.Is(unicode.Cf, r) {
			marks = 0
			hasBase = !unicode.IsSpace(r)
		}
		if len(out) >= maxRunes {
			truncated = true
			break
		}
		out = append(out, r)
	}
	if truncated && maxRunes > 0 {
		if len(out) >= maxRunes {
			out = out[:maxRunes-1]
		}
		out = append(out, '…')
	}
	return string(out)
}
