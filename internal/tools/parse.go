package tools

import (
	"fmt"
	"net/url"
	"path"
)

func ParseURI(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		panic(err)
	}

	lastPath := path.Base(u.Path)

	result := lastPath
	if u.RawQuery != "" {
		result = fmt.Sprintf("%s?%s", lastPath, u.RawQuery)
	}

	return result
}
