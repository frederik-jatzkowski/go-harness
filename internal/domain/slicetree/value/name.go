package slicetreevalue

import "strings"

// Name is a directory, file, or external name that is compared without case and
// separators.
type Name string

// Matches reports whether two names differ only in case and separators.
func (n Name) Matches(other Name) bool { return n.normal() == other.normal() }

func (n Name) normal() string {
	return strings.ToLower(strings.NewReplacer("-", "", "_", "", ".", "").Replace(string(n)))
}
