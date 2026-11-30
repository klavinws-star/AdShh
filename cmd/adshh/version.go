package main

const version = "2.0.0-rc.1"
const versionShort = "2.0"

func samePIDs(a, b map[uint32]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for p := range a {
		if !b[p] {
			return false
		}
	}
	return true
}

func overlapPIDs(a, b map[uint32]bool) bool {
	for p := range a {
		if b[p] {
			return true
		}
	}
	return false
}
