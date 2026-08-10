package settings

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

const maxHeaderLinks = 10

// HeaderLink is an operator-defined link displayed in the application header.
type HeaderLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// ParseHeaderLinks parses and validates a JSON array of header links.
func ParseHeaderLinks(value string) ([]HeaderLink, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}

	var links []HeaderLink
	if err := json.Unmarshal([]byte(value), &links); err != nil {
		return nil, fmt.Errorf("headerLinks must be a JSON array of label and url objects: %w", err)
	}
	if len(links) > maxHeaderLinks {
		return nil, fmt.Errorf("headerLinks supports at most %d links", maxHeaderLinks)
	}

	for index := range links {
		links[index].Label = strings.TrimSpace(links[index].Label)
		links[index].URL = strings.TrimSpace(links[index].URL)
		if links[index].Label == "" {
			return nil, fmt.Errorf("headerLinks[%d].label must not be empty", index)
		}
		if len(links[index].Label) > 40 {
			return nil, fmt.Errorf("headerLinks[%d].label must not exceed 40 characters", index)
		}

		parsed, err := url.Parse(links[index].URL)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return nil, fmt.Errorf("headerLinks[%d].url must be an absolute HTTP or HTTPS URL", index)
		}
	}

	return links, nil
}
