// Package plugin defines the interface between go-harness and its plugins.
//
// A plugin needs only [Plugin] and [Instance]. Implement the optional interfaces
// in this package to own directories, take part in recognition, document
// conventions for coding agents, or provide a report.
package plugin

// Plugin is a compiled-in extension. It is enabled by its block under `plugins`
// in the configuration file.
type Plugin interface {
	// Name is the configuration key, the report name, and the name of the skill
	// reference. Use lowercase letters, digits, hyphens, and underscores, and
	// start with a letter.
	Name() string
	// New creates the plugin for one run from its configuration block. It must
	// work before the module's source compiles.
	New(config Config) (Instance, error)
}

// Instance is a configured plugin. It handles a single run, so it can keep state
// between Recognize and Check.
type Instance interface {
	// Check reports rule violations. It runs only if no plugin reported a finding
	// during recognition.
	Check(pass *Pass)
}

// Claimer is an optional [Instance] interface for plugins that own directories.
// Once an enabled plugin claims a directory, every package in the module must be
// claimed or unchecked.
type Claimer interface {
	Claims() []Claim
}

// Claim assigns a directory and its descendants to a plugin.
type Claim struct {
	// Path is a clean, slash-separated directory relative to the module root.
	Path string
	// Unchecked lists exempt packages relative to Path. A whole `**` segment
	// matches zero or more directories.
	Unchecked []string
}

// Recognizer is an optional [Instance] interface. Every Recognize runs before
// any Check or Report. Findings reported here stop the run, so use them for
// source whose structure the plugin cannot interpret.
type Recognizer interface {
	Recognize(pass *Pass)
}

// Documenter is an optional [Instance] interface that contributes to the
// generated agent skill.
type Documenter interface {
	Skill(context SkillContext) (Skill, error)
}

// Reporter is an optional [Instance] interface that provides
// `go-harness report <plugin>`.
type Reporter interface {
	// Concepts lists the group names a report can contain, in display order.
	Concepts() []string
	// Report describes the whole module. go-harness sorts and filters the result.
	Report(pass *Pass) (Report, error)
}

// Permissioner is an optional [Plugin] interface that declares the keys allowed
// in the plugin's `permissions` block.
type Permissioner interface {
	Permissions() []Permission
}

// Permission describes a decision that the generated skill can regulate.
type Permission struct {
	// Key is the configuration key.
	Key string
	// Label is the heading in the skill.
	Label string
	// Action completes the sentence "You may ...".
	Action string
	// Default is the policy for an omitted key: free, confirm, avoid, or empty
	// to leave the item out.
	Default string
}
