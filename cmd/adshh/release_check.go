package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const releaseAPI = "https://api.github.com/repos/klavinws-star/AdShh/releases/latest"
const releasePage = "https://github.com/klavinws-star/AdShh/releases/tag/"

var stableTag = regexp.MustCompile(`^v?(0|[1-9][0-9]{0,4})\.(0|[1-9][0-9]{0,4})\.(0|[1-9][0-9]{0,4})$`)

type releaseVersion [3]int

func parseStableVersion(s string) (releaseVersion, error) {
	var v releaseVersion
	m := stableTag.FindStringSubmatch(s)
	if m == nil {
		return v, fmt.Errorf("invalid stable version")
	}
	for i := range v {
		v[i], _ = strconv.Atoi(m[i+1])
	}
	return v, nil
}
func (v releaseVersion) newerThan(other releaseVersion) bool {
	for i := range v {
		if v[i] != other[i] {
			return v[i] > other[i]
		}
	}
	return false
}

type releaseInfo struct {
	Version   string
	URL       string
	Available bool
}

func checkLatestRelease(ctx context.Context, client *http.Client, endpoint, current string) (releaseInfo, error) {
	var result releaseInfo
	installed, err := parseStableVersion(current)
	if err != nil {
		return result, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return result, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "AdShh-release-check")
	resp, err := client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf("release service HTTP %d", resp.StatusCode)
	}
	const max = 1024 * 1024
	raw, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err != nil {
		return result, err
	}
	if len(raw) > max {
		return result, fmt.Errorf("release response too large")
	}
	var payload struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err = json.Unmarshal(raw, &payload); err != nil {
		return result, err
	}
	if payload.Draft || payload.Prerelease || !strings.HasPrefix(payload.Tag, "v") {
		return result, fmt.Errorf("not a stable release")
	}
	latest, err := parseStableVersion(payload.Tag)
	if err != nil {
		return result, err
	}
	result = releaseInfo{Version: strings.TrimPrefix(payload.Tag, "v"), URL: releasePage + payload.Tag, Available: latest.newerThan(installed)}
	return result, nil
}
func fetchLatestRelease(ctx context.Context, current string) (releaseInfo, error) {
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
	return checkLatestRelease(ctx, client, releaseAPI, current)
}
