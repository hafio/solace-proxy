package validate

import (
	pathpkg "path"
	"strings"
)

const (
	maxPathLen = 4096

	pathHint = "write the full path from the root, clean, such as /run/secrets/semp-password"
)

// FilePath validates a file path of the config: absolute, clean, no ".."
// element. Absolute means rooted at "/" or, for a Windows build, a drive
// letter followed by a colon and a separator ("C:\secrets\x" or
// "C:/secrets/x"); the check is textual and identical on every OS, so
// check-config gives the same answer everywhere. Only letters, digits and
// . _ - + @ , = : space and the separators are accepted: control
// characters, shell metacharacters, quotes, percent signs, angle brackets
// and non-ASCII characters are refused. The empty string is refused; wrap
// with Optional where it means "not set". The path is not checked against
// the file system (that is config.ResolveFiles).
func FilePath(field, value string) error {
	if value == "" {
		return NewError(field, value, "empty", pathHint)
	}
	if len(value) > maxPathLen {
		return NewError(field, value, "longer than 4096 bytes", pathHint)
	}
	rooted := strings.HasPrefix(value, "/")
	drive := !rooted && len(value) >= 3 && (isLower(value[0]) || isUpper(value[0])) && value[1] == ':' && (value[2] == '\\' || value[2] == '/')
	if !rooted && !drive {
		return NewError(field, value, "not an absolute path", pathHint)
	}
	rest := value
	if drive {
		rest = strings.ReplaceAll(value[2:], "\\", "/")
	}
	for i := 0; i < len(rest); i++ {
		if c := rest[i]; !pathByte(c) || (drive && c == ':') {
			return NewError(field, value, "contains a character a path may not have", pathHint)
		}
	}
	for _, elem := range strings.Split(rest, "/") {
		if elem == ".." {
			return NewError(field, value, "contains a .. element", "write the resolved path, without ..")
		}
	}
	if rest == "/" {
		return NewError(field, value, "names the root, not a file", pathHint)
	}
	if pathpkg.Clean(rest) != rest {
		return NewError(field, value, "is not clean (a doubled or trailing separator, or a . element)", "remove doubled and trailing separators and . elements")
	}
	return nil
}

// pathByte reports whether c may appear in a path: letters, digits and
// . _ - + @ , = : space and the slash.
func pathByte(c byte) bool {
	return isLower(c) || isUpper(c) || isDigit(c) || strings.IndexByte("._-+@,=: /", c) >= 0
}
