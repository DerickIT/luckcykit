package main

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

var stableVersionPattern = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
var betaVersionPattern = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)-beta\.([1-9][0-9]*)$`)
var nightlyVersionPattern = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)-nightly\.([0-9]{8})\.([0-9]{4})\.([1-9][0-9]*)\.([1-9][0-9]*)\.([0-9a-fA-F]{7})$`)

type stableVersion struct {
	major int
	minor int
	patch int
}

type previewVersion struct {
	base     stableVersion
	sequence int
	date     int
	time     int
	run      int
	attempt  int
	sha      string
}

func cmdValidateVersion(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("validate-version", stderr)
	version := fs.String("version", "", "version to validate, such as v1.6.0")
	confirm := fs.String("confirm", "", "dispatch confirmation that must match --version")
	greaterThan := fs.String("greater-than", "", "optional previously published version that --version must exceed")
	if err := fs.Parse(args); err != nil {
		return err
	}
	parsed, err := parseStableVersion(*version)
	if err != nil {
		return err
	}
	if strings.TrimSpace(*confirm) != "" && strings.TrimSpace(*confirm) != parsed.String() {
		return fmt.Errorf("confirm_version %q does not match VERSION %s", strings.TrimSpace(*confirm), parsed)
	}
	if strings.TrimSpace(*greaterThan) != "" {
		previous, err := parseStableVersion(*greaterThan)
		if err != nil {
			return fmt.Errorf("latest published version: %w", err)
		}
		if parsed.compare(previous) <= 0 {
			return fmt.Errorf("%s is not newer than published %s; updater versions are immutable and cannot be republished or rolled back in place", parsed, previous)
		}
	}
	fmt.Fprintln(stdout, parsed.String())
	return nil
}

func parseStableVersion(text string) (stableVersion, error) {
	text = strings.TrimSpace(text)
	match := stableVersionPattern.FindStringSubmatch(text)
	if match == nil {
		return stableVersion{}, fmt.Errorf("VERSION %q is not a stable vMAJOR.MINOR.PATCH tag; updater releases reject prerelease labels and raw commit SHAs", text)
	}
	return stableVersion{major: atoi(match[1]), minor: atoi(match[2]), patch: atoi(match[3])}, nil
}

func parsePreviewVersion(channel, text string) (previewVersion, error) {
	text = strings.TrimSpace(text)
	var match []string
	switch channel {
	case "beta":
		match = betaVersionPattern.FindStringSubmatch(text)
	case "nightly":
		match = nightlyVersionPattern.FindStringSubmatch(text)
	default:
		return previewVersion{}, fmt.Errorf("unsupported preview channel %q", channel)
	}
	if match == nil {
		return previewVersion{}, fmt.Errorf("version %q is invalid for %s channel", text, channel)
	}
	base, err := parseStableVersion("v" + match[1] + "." + match[2] + "." + match[3])
	if err != nil {
		return previewVersion{}, err
	}
	parsed := previewVersion{base: base}
	if channel == "beta" {
		parsed.sequence = atoi(match[4])
	} else {
		parsed.date = atoi(match[4])
		parsed.time = atoi(match[5])
		parsed.run = atoi(match[6])
		parsed.attempt = atoi(match[7])
		parsed.sha = strings.ToLower(match[8])
	}
	return parsed, nil
}

func atoi(value string) int {
	parsed, _ := strconv.Atoi(value)
	return parsed
}

func (v stableVersion) String() string {
	return fmt.Sprintf("v%d.%d.%d", v.major, v.minor, v.patch)
}

func (v stableVersion) compare(other stableVersion) int {
	switch {
	case v.major != other.major:
		return v.major - other.major
	case v.minor != other.minor:
		return v.minor - other.minor
	default:
		return v.patch - other.patch
	}
}

func parseCommitSHA(text string) (string, error) {
	text = strings.ToLower(strings.TrimSpace(text))
	if len(text) != 40 && len(text) != 64 {
		return "", fmt.Errorf("commit must be a full 40- or 64-character Git SHA")
	}
	for _, r := range text {
		hex := r >= '0' && r <= '9' || r >= 'a' && r <= 'f'
		if !hex {
			return "", fmt.Errorf("commit must be a full 40- or 64-character Git SHA")
		}
	}
	return text, nil
}
