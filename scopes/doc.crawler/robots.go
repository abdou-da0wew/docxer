package doccrawler

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type RobotsChecker struct {
	disallowed map[string]bool
	crawlDelay time.Duration
}

func FetchRobotsTxt(baseURL string, client *http.Client, userAgent string) (*RobotsChecker, error) {
	robotsURL := strings.TrimRight(baseURL, "/") + "/robots.txt"
	req, err := http.NewRequest("GET", robotsURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return &RobotsChecker{disallowed: make(map[string]bool)}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d fetching robots.txt", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return parseRobotsTxt(string(body), userAgent)
}

type ruleGroup struct {
	userAgents []string
	disallowed []string
	crawlDelay time.Duration
}

func parseRobotsTxt(content, userAgent string) (*RobotsChecker, error) {
	var groups []*ruleGroup
	var current *ruleGroup

	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		colonIdx := strings.Index(line, ":")
		if colonIdx < 0 {
			continue
		}

		field := strings.TrimSpace(line[:colonIdx])
		value := strings.TrimSpace(line[colonIdx+1:])

		switch strings.ToLower(field) {
		case "user-agent":
			if value == "" {
				continue
			}
			if current == nil || len(current.disallowed) > 0 || current.crawlDelay > 0 {
				current = &ruleGroup{}
				groups = append(groups, current)
			}
			current.userAgents = append(current.userAgents, value)
		case "disallow":
			if current == nil {
				continue
			}
			if value != "" {
				current.disallowed = append(current.disallowed, value)
			}
		case "crawl-delay":
			if current == nil {
				continue
			}
			delay, err := strconv.ParseFloat(value, 64)
			if err == nil && delay > 0 {
				current.crawlDelay = time.Duration(delay * float64(time.Second))
			}
		}
	}

	matched := findMatchingGroup(groups, userAgent)

	rc := &RobotsChecker{
		disallowed: make(map[string]bool),
	}
	if matched != nil {
		rc.crawlDelay = matched.crawlDelay
		for _, d := range matched.disallowed {
			rc.disallowed[d] = true
		}
	}

	return rc, nil
}

func findMatchingGroup(groups []*ruleGroup, userAgent string) *ruleGroup {
	uaLower := strings.ToLower(userAgent)

	for _, g := range groups {
		for _, ua := range g.userAgents {
			if strings.EqualFold(ua, uaLower) || strings.HasPrefix(uaLower, strings.ToLower(ua)) {
				return g
			}
		}
	}

	for _, g := range groups {
		for _, ua := range g.userAgents {
			if ua == "*" {
				return g
			}
		}
	}

	return nil
}

func (r *RobotsChecker) IsAllowed(urlStr string) bool {
	if len(r.disallowed) == 0 {
		return true
	}

	parsed, err := url.Parse(urlStr)
	if err != nil {
		return true
	}

	p := parsed.Path
	if p == "" {
		p = "/"
	}

	for path := range r.disallowed {
		if strings.HasPrefix(p, path) {
			return false
		}
	}

	return true
}

func (r *RobotsChecker) CrawlDelay() time.Duration {
	return r.crawlDelay
}
