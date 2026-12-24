package config

import (
	"os"
	"path/filepath"
)

// Platform represents an AI agent platform.
type Platform string

const (
	PlatformClaude      Platform = "Claude"
	PlatformAntigravity Platform = "Antigravity"
	PlatformCodex       Platform = "Codex"
	PlatformOpencode    Platform = "Opencode"
)

// AllPlatforms returns a list of all supported platforms.
func AllPlatforms() []Platform {
	return []Platform{PlatformClaude, PlatformAntigravity, PlatformCodex, PlatformOpencode}
}

// PlatformDestDir returns the destination directory for the given platform, scope, and item type.
// It returns an absolute path using the user's home directory or the current working directory.
func PlatformDestDir(platform Platform, scope Scope, itemType string) string {
	var base string
	switch scope {
	case ScopeProject:
		cwd, err := os.Getwd()
		if err != nil {
			cwd = "."
		}
		base = cwd
	default:
		home, err := os.UserHomeDir()
		if err != nil {
			home = os.Getenv("HOME")
		}
		base = home
	}

	// Native Codex custom agents are standalone TOML files. Keep them in a
	// separate source item type so Markdown persona agents are not routed to
	// platforms that cannot load the Codex format.
	if itemType == "codex-agents" {
		if platform != PlatformCodex {
			return ""
		}
		itemType = "agents"
	}

	// Antigravity (agy) subagents are Markdown too, but they need agy tool
	// names; Claude persona agents list Claude tools, which can hang an agy
	// subagent. Route the ported definitions to Antigravity only, and keep the
	// Claude-format "agents" type away from it.
	if itemType == "antigravity-agents" {
		if platform != PlatformAntigravity {
			return ""
		}
		itemType = "agents"
	} else if itemType == "agents" && platform == PlatformAntigravity {
		return ""
	}

	isTemplate := false
	if itemType == "templates" {
		itemType = ""
		isTemplate = true
	}

	// Settings live directly in the platform's config directory (e.g.
	// ~/.claude/settings.json, ./.claude/settings.json), so the destination is
	// that directory itself — not a per-item-type subdirectory.
	if itemType == "settings" {
		itemType = ""
	}

	// Codex execpolicy rules are Codex-only and user-global: Codex enforces them
	// only from ~/.codex/rules/, never a project-local dir, so this ignores scope
	// and always targets the home directory. Other platforms have no equivalent
	// and get an empty destination (the caller skips them).
	if itemType == "codex-rules" {
		if platform != PlatformCodex {
			return ""
		}
		home, err := os.UserHomeDir()
		if err != nil {
			home = os.Getenv("HOME")
		}
		return filepath.Clean(filepath.Join(home, ".codex", "rules"))
	}

	// External notifier programs are shared by Claude and Codex and installed as
	// user commands. They remain user-global even when project scope is selected
	// because both agents invoke them from the user-global executable path.
	if itemType == "notifiers" {
		if platform != PlatformClaude && platform != PlatformCodex {
			return ""
		}
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return ""
		}
		return filepath.Clean(filepath.Join(home, ".local", "bin"))
	}

	// For Project Scope templates, the destination is the project root itself
	// (e.g. ./CLAUDE.md, ./GEMINI.md, ./AGENTS.md)
	if scope == ScopeProject && isTemplate {
		return filepath.Clean(base)
	}

	var dir string
	switch platform {
	case PlatformClaude:
		dir = filepath.Join(base, ".claude", itemType)
	case PlatformAntigravity:
		// Antigravity (agy) discovery locations: the workspace customization
		// root is .agents/ (project scope), and the global customization root
		// is ~/.gemini/config/ (user scope).
		switch {
		case isTemplate:
			// User-scope instruction file → ~/.gemini/GEMINI.md.
			// (Project-scope templates already returned at the project root.)
			dir = filepath.Join(base, ".gemini")
		case scope == ScopeProject:
			dir = filepath.Join(base, ".agents", itemType)
		default:
			dir = filepath.Join(base, ".gemini", "config", itemType)
		}
	case PlatformCodex:
		if !isTemplate && itemType == "skills" {
			// Codex standardizes on .agents/ directory for skills
			dir = filepath.Join(base, ".agents", itemType)
		} else {
			dir = filepath.Join(base, ".codex", itemType)
		}
	case PlatformOpencode:
		if scope == ScopeProject {
			dir = filepath.Join(base, ".config", "opencode", itemType)
		} else {
			dir = filepath.Join(base, ".config", "opencode", itemType)
		}
	default:
		// Unknown platform - return empty string to indicate failure or handled elsewhere
		return ""
	}
	return filepath.Clean(dir)
}

// DestItemName returns the mapper from a source-relative item path to its path
// under PlatformDestDir. Claude Code and Antigravity only discover skills one
// level deep (<dir>/skills/<name>/SKILL.md), and Antigravity loads subagents
// only from <dir>/agents/<name>.md, so those items are linked by basename;
// every other platform and item type keeps the relative path.
//
// Args:
//
//	platform (Platform): Target platform.
//	itemType (string):   Item type (e.g. "skills").
//
// Returns:
//
//	destName (func(string) string): Destination path mapper.
func DestItemName(platform Platform, itemType string) func(string) string {
	switch {
	case itemType == "skills" && (platform == PlatformClaude || platform == PlatformAntigravity),
		itemType == "antigravity-agents" && platform == PlatformAntigravity:
		return filepath.Base
	}
	return func(item string) string { return item }
}
