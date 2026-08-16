package slugcase

import (
	"strings"
	"unicode"
)

// 把任意串先切成"单词块"：连续字母数字算一块，大写字母开头的块会按大小写边界再拆。
// 比如 "HTTPServer" -> ["HTTP", "Server"]，"foo_barBaz" -> ["foo", "bar", "Baz"]。
func words(s string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if i > 0 {
				prev := runes[i-1]
				// foo|Bar：小写转大写的边界断开
				if unicode.IsLower(prev) && unicode.IsUpper(r) {
					flush()
				}
				// HTT|P 当整块 HTTP 是大写、P 后面是小写时，把前一个大写块切出来保留缩写
				if unicode.IsUpper(prev) && unicode.IsUpper(r) && i+1 < len(runes) && unicode.IsLower(runes[i+1]) {
					flush()
				}
			}
			cur.WriteRune(r)
		default:
			flush()
		}
	}
	flush()
	return out
}

func allUpper(s string) bool {
	for _, r := range s {
		if unicode.IsLower(r) {
			return false
		}
	}
	return s != ""
}

// Camel 转小驼峰: "foo_bar" -> "fooBar"
func Camel(s string) string {
	ws := words(s)
	var b strings.Builder
	for i, w := range ws {
		if i == 0 {
			b.WriteString(lowerFirst(w))
			continue
		}
		b.WriteString(capWord(w))
	}
	return b.String()
}

// Pascal 转大驼峰: "foo_bar" -> "FooBar"
func Pascal(s string) string {
	var b strings.Builder
	for _, w := range words(s) {
		b.WriteString(capWord(w))
	}
	return b.String()
}

// Snake 转蛇形: "fooBar" -> "foo_bar"
func Snake(s string) string {
	var b strings.Builder
	for i, w := range words(s) {
		if i > 0 {
			b.WriteByte('_')
		}
		b.WriteString(strings.ToLower(w))
	}
	return b.String()
}

// Kebab 转烤串: "fooBar" -> "foo-bar"
func Kebab(s string) string {
	var b strings.Builder
	for i, w := range words(s) {
		if i > 0 {
			b.WriteByte('-')
		}
		b.WriteString(strings.ToLower(w))
	}
	return b.String()
}

// 全大写且长度大于 1 的块当缩写处理，Pascal 里保持原样（HTTP），不强行改成 Http。
func capWord(w string) string {
	if allUpper(w) && len([]rune(w)) > 1 {
		return w
	}
	r := []rune(w)
	if len(r) == 0 {
		return w
	}
	return string(unicode.ToUpper(r[0])) + strings.ToLower(string(r[1:]))
}

func lowerFirst(w string) string {
	if allUpper(w) && len([]rune(w)) > 1 {
		return strings.ToLower(w)
	}
	r := []rune(w)
	if len(r) == 0 {
		return w
	}
	return string(unicode.ToLower(r[0])) + strings.ToLower(string(r[1:]))
}
