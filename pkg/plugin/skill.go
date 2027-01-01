package plugin

import "slices"

// Skill is a plugin's part of the generated agent skill, written as Markdown.
type Skill struct {
	// Title is the heading of the plugin's section in SKILL.md.
	Title string
	// Summary is the section's text. Keep it short, because agents always read it.
	Summary string
	// Reference is the optional content of references/<plugin>.md, which agents
	// open when they need it. Start with a level 1 heading.
	Reference string
}

// SkillContext describes the configuration that the skill is generated for.
type SkillContext struct {
	// Plugins lists the enabled plugins.
	Plugins []string
}

// Enabled reports whether a plugin is enabled.
func (c SkillContext) Enabled(name string) bool { return slices.Contains(c.Plugins, name) }
