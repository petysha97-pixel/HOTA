package service

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

var githubOwnerPattern = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,37}[A-Za-z0-9])?$`)
var githubRepoPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}$`)

// Разрешаем только HTTPS-ссылку на репозиторий github.com. Пустая строка удаляет ссылку.
func ValidateProjectRepo(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	invalid := errors.New("укажите ссылку вида https://github.com/owner/repository без параметров и токенов")
	if len(value) > 2048 {
		return "", invalid
	}
	u, err := url.Parse(value)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "github.com") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" {
		return "", invalid
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) != 2 || !githubOwnerPattern.MatchString(parts[0]) || !githubRepoPattern.MatchString(parts[1]) || parts[1] == "." || parts[1] == ".." {
		return "", invalid
	}
	path := "/" + parts[0] + "/" + parts[1]
	if u.Path != path && u.Path != path+"/" {
		return "", invalid
	}
	return "https://github.com" + path, nil
}
