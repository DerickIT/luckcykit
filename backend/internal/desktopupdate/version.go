package desktopupdate

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var stableVersion = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
var betaVersion = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)-beta\.([1-9][0-9]*)$`)
var nightlyVersion = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)-nightly\.([0-9]{8})\.([0-9]{4})\.([1-9][0-9]*)\.([1-9][0-9]*)\.([0-9a-fA-F]{7})$`)
var gitSHA = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)
var sha256Hex = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

type versionTriple struct {
	major int
	minor int
	patch int
}

func parseStableVersion(value string) (versionTriple, error) {
	value = strings.TrimSpace(value)
	match := stableVersion.FindStringSubmatch(value)
	if match == nil {
		return versionTriple{}, fmt.Errorf("版本号无效")
	}
	major, a := strconv.Atoi(match[1])
	minor, b := strconv.Atoi(match[2])
	patch, c := strconv.Atoi(match[3])
	if a != nil || b != nil || c != nil {
		return versionTriple{}, fmt.Errorf("版本号无效")
	}
	return versionTriple{major: major, minor: minor, patch: patch}, nil
}

type previewVersionValue struct {
	base     versionTriple
	sequence int
	date     int
	time     int
	run      int
	attempt  int
	sha      string
}

func compareChannel(channel, current, latest string) (int, error) {
	if channel == "stable" {
		return compareStable(current, latest)
	}
	currentVersion, err := parsePreviewVersion(channel, current)
	if err != nil {
		return -1, nil
	}
	latestVersion, err := parsePreviewVersion(channel, latest)
	if err != nil {
		return 0, err
	}
	return comparePreview(currentVersion, latestVersion), nil
}

func parsePreviewVersion(channel, value string) (previewVersionValue, error) {
	value = strings.TrimSpace(value)
	var match []string
	switch channel {
	case "beta":
		match = betaVersion.FindStringSubmatch(value)
	case "nightly":
		match = nightlyVersion.FindStringSubmatch(value)
	default:
		return previewVersionValue{}, fmt.Errorf("更新通道无效")
	}
	if match == nil {
		return previewVersionValue{}, fmt.Errorf("预发布版本号无效")
	}
	base, err := parseStableVersion("v" + match[1] + "." + match[2] + "." + match[3])
	if err != nil {
		return previewVersionValue{}, err
	}
	parsed := previewVersionValue{base: base}
	if channel == "beta" {
		parsed.sequence, err = strconv.Atoi(match[4])
	} else {
		parsed.date, err = strconv.Atoi(match[4])
		if err == nil {
			parsed.time, err = strconv.Atoi(match[5])
		}
		if err == nil {
			parsed.run, err = strconv.Atoi(match[6])
		}
		if err == nil {
			parsed.attempt, err = strconv.Atoi(match[7])
		}
		parsed.sha = strings.ToLower(match[8])
	}
	if err != nil {
		return previewVersionValue{}, fmt.Errorf("预发布版本号无效")
	}
	return parsed, nil
}

func comparePreview(current, latest previewVersionValue) int {
	if cmp := compareTriple(current.base, latest.base); cmp != 0 {
		return cmp
	}
	if current.date != latest.date {
		if current.date < latest.date {
			return -1
		}
		return 1
	}
	if current.time != latest.time {
		if current.time < latest.time {
			return -1
		}
		return 1
	}
	if current.sequence != latest.sequence {
		if current.sequence < latest.sequence {
			return -1
		}
		return 1
	}
	if current.run != latest.run {
		if current.run < latest.run {
			return -1
		}
		return 1
	}
	if current.attempt != latest.attempt {
		if current.attempt < latest.attempt {
			return -1
		}
		return 1
	}
	if current.sha < latest.sha {
		return -1
	}
	if current.sha > latest.sha {
		return 1
	}
	return 0
}

func compareStable(current, latest string) (int, error) {
	latestTriple, err := parseStableVersion(latest)
	if err != nil {
		return 0, err
	}
	currentTriple, err := parseStableVersion(current)
	if err != nil {
		// Non-release builds (dev) may move forward onto a published tag.
		return -1, nil
	}
	return compareTriple(currentTriple, latestTriple), nil
}

func compareTriple(current, latest versionTriple) int {
	switch {
	case current.major < latest.major:
		return -1
	case current.major > latest.major:
		return 1
	case current.minor < latest.minor:
		return -1
	case current.minor > latest.minor:
		return 1
	case current.patch < latest.patch:
		return -1
	case current.patch > latest.patch:
		return 1
	default:
		return 0
	}
}
