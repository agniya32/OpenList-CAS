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

func chineseToPinyin(s string) string {
	args := pinyin.NewArgs()
	args.Style = pinyin.Normal
	args.Fallback = func(r rune, a pinyin.Args) []string {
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

func containsHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func sanitizeCore(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "unnamed"
	}
	ext := path.Ext(name)
	base := strings.TrimSuffix(name, ext)
	base = MappingName(base)
	replacer := strings.NewReplacer(
		"/", "_", "\\", "_", ":", "_", "*", "_", "?", "_",
		"\"", "_", "<", "_", ">", "_", "|", "_",
		"\n", " ", "\r", " ", "\t", " ",
	)
	base = replacer.Replace(base)
	base = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, base)
	base = strings.Trim(base, ". ")
	if base == "" {
		base = "unnamed"
	}
	name = base + ext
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

// SanitizeFileName cleans illegal characters only. Does NOT convert Chinese to pinyin.
func SanitizeFileName(name string) string {
	return sanitizeCore(name)
}

// SanitizeFileNameWithPinyin converts Chinese to pinyin + cleans illegal chars.
// Only for copy-task retry when driver rejects the name.
func SanitizeFileNameWithPinyin(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "unnamed"
	}
	ext := path.Ext(name)
	base := strings.TrimSuffix(name, ext)
	if containsHan(base) {
		base = chineseToPinyin(base)
	}
	return sanitizeCore(base + ext)
}

func IsLikelyInvalidNameError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	keywords := []string{
		"名称不可用", "请更换后重试", "文件名不合法", "文件名非法",
		"invalid name", "illegal name", "invalid filename", "illegal filename",
		"name is not available", "name not allowed", "invalid file name",
		"file name contains", "unsupported character", "非法字符", "不支持的字符",
		"文件名过长", "name too long",
	}
	for _, kw := range keywords {
		if strings.Contains(msg, strings.ToLower(kw)) {
			return true
		}
	}
	return false
}

var DEC = map[string]string{"-": "+", "_": "/", ".": "="}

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

func GetNoneEmpty(strArr ...string) string {
	for _, s := range strArr {
		if len(s) > 0 {
			return s
		}
	}
	return ""
}
