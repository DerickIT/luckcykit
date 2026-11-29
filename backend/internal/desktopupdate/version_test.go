package desktopupdate

import "testing"

func TestCompareStableRejectsEqualAndDowngrade(t *testing.T) {
	cmp, err := compareStable("v1.5.1", "v1.5.1")
	if err != nil || cmp != 0 {
		t.Fatalf("equal = %d %v", cmp, err)
	}
	cmp, err = compareStable("v1.5.1", "v1.4.0")
	if err != nil || cmp <= 0 {
		t.Fatalf("downgrade = %d %v", cmp, err)
	}
	cmp, err = compareStable("v1.5.1", "v1.6.0")
	if err != nil || cmp >= 0 {
		t.Fatalf("upgrade = %d %v", cmp, err)
	}
	cmp, err = compareStable("dev", "v1.6.0")
	if err != nil || cmp >= 0 {
		t.Fatalf("dev = %d %v", cmp, err)
	}
}

func TestNightlyPreviewVersionOrderingIncludesRunAttempt(t *testing.T) {
	first := "v2.2.5-nightly.20261129.1830.42.1.a1b2c3d"
	secondAttempt := "v2.2.5-nightly.20261129.1830.42.2.a1b2c3d"
	laterRun := "v2.2.5-nightly.20261129.1830.43.1.abcdef0"

	for _, tc := range []struct {
		name, current, latest string
		want                  int
	}{
		{"same version", first, first, 0},
		{"rerun attempt", first, secondAttempt, -1},
		{"new run", secondAttempt, laterRun, -1},
		{"older attempt", secondAttempt, first, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := compareChannel("nightly", tc.current, tc.latest)
			if err != nil || got != tc.want {
				t.Fatalf("compareChannel() = %d, %v; want %d", got, err, tc.want)
			}
		})
	}
}
