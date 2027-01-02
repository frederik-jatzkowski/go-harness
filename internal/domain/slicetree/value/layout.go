package slicetreevalue

// Layout describes where the packages of a slice tree belong.
type Layout struct {
	// Root is the directory of the tree.
	Root string
	// Rule names the findings about misplaced packages.
	Rule string
	// DepthOption is the configuration key of MaxDepth.
	DepthOption string
	// MaxDepth limits slice nesting. Zero means unlimited.
	MaxDepth int
	// Container is set if the root only groups slices. Slices directly below it
	// then have depth 0. Otherwise, the root itself is the slice at depth 0.
	Container bool
	// Roles lists the directories within a slice that are not child slices.
	Roles []string
}
