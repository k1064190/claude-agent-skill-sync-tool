package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlatformDestDir(t *testing.T) {
	// Let's just check the suffix since base dir can vary by user/cwd
	tests := []struct {
		platform Platform
		scope    Scope
		itemType string
		expected string // We will check if it ends with this
	}{
		{PlatformClaude, ScopeUser, "skills", filepath.Join(".claude", "skills")},
		// Antigravity user scope → global customization root ~/.gemini/config/.
		{PlatformAntigravity, ScopeUser, "skills", filepath.Join(".gemini", "config", "skills")},
		{PlatformAntigravity, ScopeUser, "rules", filepath.Join(".gemini", "config", "rules")},
		{PlatformAntigravity, ScopeUser, "templates", ".gemini"},
		// Antigravity project scope → workspace customization root .agents/.
		{PlatformAntigravity, ScopeProject, "skills", filepath.Join(".agents", "skills")},
		{PlatformAntigravity, ScopeProject, "rules", filepath.Join(".agents", "rules")},
		{PlatformCodex, ScopeProject, "agents", filepath.Join(".codex", "agents")},
		{PlatformCodex, ScopeUser, "codex-agents", filepath.Join(".codex", "agents")},
		{PlatformAntigravity, ScopeUser, "antigravity-agents", filepath.Join(".gemini", "config", "agents")},
		{PlatformAntigravity, ScopeProject, "antigravity-agents", filepath.Join(".agents", "agents")},
		{PlatformCodex, ScopeProject, "codex-agents", filepath.Join(".codex", "agents")},
		{PlatformClaude, ScopeUser, "notifiers", filepath.Join(".local", "bin")},
		{PlatformCodex, ScopeUser, "notifiers", filepath.Join(".local", "bin")},
		{PlatformCodex, ScopeProject, "notifiers", filepath.Join(".local", "bin")},
		// codex-rules is user-global regardless of scope: Codex enforces from
		// ~/.codex/rules/ only, so project scope must NOT point at ./.codex/rules.
		{PlatformCodex, ScopeUser, "codex-rules", filepath.Join(".codex", "rules")},
		{PlatformCodex, ScopeProject, "codex-rules", filepath.Join(".codex", "rules")},
		{PlatformOpencode, ScopeUser, "templates", filepath.Join(".config", "opencode")},
		{PlatformClaude, ScopeProject, "templates", "."},      // Project root
		{PlatformAntigravity, ScopeProject, "templates", "."}, // Project root
		{PlatformCodex, ScopeProject, "templates", "."},       // Project root
	}

	for _, tt := range tests {
		result := PlatformDestDir(tt.platform, tt.scope, tt.itemType)
		// Clean the expected path
		expected := tt.expected
		if expected == "." {
			cwd, _ := os.Getwd()
			if result != cwd {
				t.Errorf("PlatformDestDir(%v, %v, %v) = %v; expected project root %v",
					tt.platform, tt.scope, tt.itemType, result, cwd)
			}
			continue
		}

		if !strings.HasSuffix(result, expected) {
			t.Errorf("PlatformDestDir(%v, %v, %v) = %v; expected to end with %v",
				tt.platform, tt.scope, tt.itemType, result, expected)
		}
	}
}

func TestPlatformDestDirNotifiersRejectsUnsupportedPlatforms(t *testing.T) {
	for _, platform := range []Platform{PlatformAntigravity, PlatformOpencode} {
		if got := PlatformDestDir(platform, ScopeUser, "notifiers"); got != "" {
			t.Errorf("PlatformDestDir(%v, ScopeUser, notifiers) = %q; want empty", platform, got)
		}
	}
}

func TestPlatformDestDirNotifiersRequiresHome(t *testing.T) {
	t.Setenv("HOME", "")
	if got := PlatformDestDir(PlatformCodex, ScopeUser, "notifiers"); got != "" {
		t.Errorf("PlatformDestDir(Codex, ScopeUser, notifiers) = %q; want empty without a home directory", got)
	}
}

func TestPlatformDestDirCodexAgentsRejectsOtherPlatforms(t *testing.T) {
	for _, platform := range []Platform{PlatformClaude, PlatformAntigravity, PlatformOpencode} {
		if got := PlatformDestDir(platform, ScopeUser, "codex-agents"); got != "" {
			t.Errorf("PlatformDestDir(%v, ScopeUser, codex-agents) = %q; want empty", platform, got)
		}
	}
}

func TestDestItemName(t *testing.T) {
	nested := filepath.Join("group", "skill")
	for _, c := range []struct {
		platform Platform
		itemType string
	}{
		{PlatformClaude, "skills"},
		{PlatformAntigravity, "skills"},
		{PlatformAntigravity, "antigravity-agents"},
	} {
		if got := DestItemName(c.platform, c.itemType)(nested); got != "skill" {
			t.Errorf("%s %s: got %q; want %q", c.platform, c.itemType, got, "skill")
		}
	}
	for _, c := range []struct {
		platform Platform
		itemType string
	}{
		{PlatformClaude, "agents"},
		{PlatformCodex, "skills"},
		{PlatformOpencode, "skills"},
	} {
		if got := DestItemName(c.platform, c.itemType)(nested); got != nested {
			t.Errorf("%s %s: got %q; want %q", c.platform, c.itemType, got, nested)
		}
	}
}

func TestAntigravityAgentsRouting(t *testing.T) {
	for _, platform := range []Platform{PlatformClaude, PlatformCodex, PlatformOpencode} {
		if got := PlatformDestDir(platform, ScopeUser, "antigravity-agents"); got != "" {
			t.Errorf("PlatformDestDir(%v, ScopeUser, antigravity-agents) = %q; want empty", platform, got)
		}
	}
	if got := PlatformDestDir(PlatformAntigravity, ScopeUser, "agents"); got != "" {
		t.Errorf("PlatformDestDir(Antigravity, ScopeUser, agents) = %q; want empty", got)
	}
	if got := PlatformDestDir(PlatformClaude, ScopeUser, "agents"); got == "" {
		t.Error("Claude agents destination must stay set")
	}
}
