package main

import (
	"fmt"
	"regexp"
	"strconv"
)

// Vortex Code: vtx-CCC-NNN. CCC = category code, NNN = model number inside the category.
// Both are at least 3 digits, left-padded with zeros; larger numbers are never truncated.
var vcodeRe = regexp.MustCompile(`^vtx-(\d{3,9})-(\d{3,9})$`)

func parseVortexCode(s string) (cat, num int, err error) {
	m := vcodeRe.FindStringSubmatch(s)
	if m == nil {
		return 0, 0, fmt.Errorf("invalid Vortex Code %q (expected vtx-CCC-NNN)", s)
	}
	cat, _ = strconv.Atoi(m[1])
	num, _ = strconv.Atoi(m[2])
	if cat < 1 || num < 1 {
		return 0, 0, fmt.Errorf("invalid Vortex Code %q (numbers start at 001)", s)
	}
	return cat, num, nil
}

func formatVortexCode(cat, num int) string { return fmt.Sprintf("vtx-%03d-%03d", cat, num) }
