package utils

import (
	"encoding/base64"
	"path"
	"strings"
	"unicode"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/mozillazg/go-pinyin"
)

func MappingName(name string) string {
	for k, v := range conf.FilenameCharMap {
		name = strings.ReplaceAll(name, k, v)
	}
	return name
}

// chineseToPinyin converts Han characters in s to pinyin (no tone), keeping other runes as-is.
// Example: "测试文件.mp4" -> "ceshiwenjian.mp4"
func chineseToPinyin(s string) string {
	args := pinyin.NewArgs()
	args.Style = pinyin.Normal // no tone marks
	args.Fallback = func(r rune, a pinyin.Args) []string {
		// keep non-Chinese characters unchanged
		return []string{string(r)}
	}

	var b strings.Builder
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			py := pinyin.SinglePinyin(r, args)
			if len(py) > 0 && py[0] != "" {
				b.WriteString(py[0])
			} else {
				b.WriteRune(r)
			}
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// containsHan reports whether s contains any Chinese (Han) character.
func containsHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// SanitizeFileName cleans a filename so it is accepted by most cloud storage drivers.
// - Applies user-configured FilenameCharMap
// - Converts Chinese characters to pinyin (e.g. 测试 -> ceshi)
// - Removes common illegal characters
// - Trims leading/trailing dots & spaces
// - Avoids Windows reserved names
// Safe for all drivers (189, 115, Aliyun, Baidu, Local...).
func SanitizeFileName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "unnamed"
	}

	// Keep extension so pinyin conversion only affects the base name
	ext := path.Ext(name)
	base := strings.TrimSuffix(name, ext)

	// 1. Apply user-configured mapping first
	base = MappingName(base)

	// 2. Convert Chinese to pinyin if present
	if containsHan(base) {
		base = chineseToPinyin(base)
	}

	// 3. Replace remaining common illegal characters
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
		"\n", " ",
		"\r", " ",
		"\t", " ",
	)
	base = replacer.Replace(base)

	// 4. Remove control characters
	base = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, base)

	// 5. Trim leading/trailing dots and spaces
	base = strings.Trim(base, ". ")

	if base == "" {
		base = "unnamed"
	}

	name = base + ext

	// 6. Avoid Windows reserved device names
	checkBase := strings.ToUpper(base)
	reserved := map[string]bool{
		"CON": true, "PRN": true, "AUX": true, "NUL": true,
		"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true,
		"COM6": true, "COM7": true, "COM8": true, "COM9": true,
		"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true,
		"LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
	}
	if reserved[checkBase] {
		name = "_" + name
	}

	// 7. Length limit
	runes := []rune(name)
	if len(runes) > 200 {
		if len(ext) > 0 && len(ext) < 30 {
			name = string(runes[:200-len([]rune(ext))]) + ext
		} else {
			name = string(runes[:200])
		}
	}

	return name
}

// IsLikelyInvalidNameError returns true if the error message looks like a
// filename rejection from a cloud driver (Chinese or English).
func IsLikelyInvalidNameError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	keywords := []string{
		"名称不可用",
		"请更换后重试",
		"文件名不合法",
		"文件名非法",
		"invalid name",
		"illegal name",
		"invalid filename",
		"illegal filename",
		"name is not available",
		"name not allowed",
		"invalid file name",
		"file name contains",
		"unsupported character",
		"非法字符",
		"不支持的字符",
		"文件名过长",
		"name too long",
	}
	for _, kw := range keywords {
		if strings.Contains(msg, strings.ToLower(kw)) {
			return true
		}
	}
	return false
}

var DEC = map[string]string{
	"-": "+",
	"_": "/",
	".": "=",
}

func SafeAtob(data string) (string, error) {
	for k, v := range DEC {
		data = strings.ReplaceAll(data, k, v)
	}
	bytes, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", err
	}
	return string(bytes), err
}

// GetNoneEmpty returns the first non-empty string, return empty if all empty
func GetNoneEmpty(strArr ...string) string {
	for _, s := range strArr {
		if len(s) > 0 {
			return s
		}
	}
	return ""
}
