package hooks

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/geowa4/skill-keeper/internal/plugin"
)

// hookJSON represents a single hook command in settings.json.
type hookJSON struct {
	Type    string `json:"type"`
	Command string `json:"command,omitempty"`
	Prompt  string `json:"prompt,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
}

// hookMatcherJSON represents a matcher with its hooks in settings.json.
type hookMatcherJSON struct {
	Matcher string     `json:"matcher,omitempty"`
	Hooks   []hookJSON `json:"hooks"`
}

// settingsJSON represents the structure of .claude/settings.json or settings.local.json.
type settingsJSON struct {
	Hooks map[string][]hookMatcherJSON `json:"hooks,omitempty"`
}

// Conflict represents a naming conflict when hooks with the same event/matcher
// are defined in multiple sources.
type Conflict struct {
	Event      string       // Hook event name
	Matcher    string       // Matcher pattern
	OldHook    plugin.Hook  // The hook that was there before
	NewHook    plugin.Hook  // The hook that's being added
}

// ReadSettingsFile reads and parses hooks from a settings file.
// Returns an empty slice if the file doesn't exist.
func ReadSettingsFile(path string) ([]plugin.Hook, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading settings file: %w", err)
	}

	var settings settingsJSON
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, fmt.Errorf("parsing settings file: %w", err)
	}

	var hooks []plugin.Hook
	for eventName, matchers := range settings.Hooks {
		for _, matcher := range matchers {
			for _, hookCmd := range matcher.Hooks {
				hook := plugin.Hook{
					Event:      eventName,
					Matcher:    matcher.Matcher,
					Type:       hookCmd.Type,
					Command:    hookCmd.Command,
					Prompt:     hookCmd.Prompt,
					Timeout:    hookCmd.Timeout,
					SourcePath: path,
				}
				hooks = append(hooks, hook)
			}
		}
	}

	return hooks, nil
}

// WriteSettingsFile writes hooks to a settings file.
// Creates or overwrites the file at the given path.
func WriteSettingsFile(path string, hooks []plugin.Hook) error {
	settings := settingsJSON{
		Hooks: make(map[string][]hookMatcherJSON),
	}

	// Group hooks by event name
	hooksByEvent := make(map[string][]plugin.Hook)
	for _, hook := range hooks {
		hooksByEvent[hook.Event] = append(hooksByEvent[hook.Event], hook)
	}

	// Convert to settings JSON structure
	for eventName, eventHooks := range hooksByEvent {
		// Group by matcher within each event
		hooksByMatcher := make(map[string][]plugin.Hook)
		for _, hook := range eventHooks {
			hooksByMatcher[hook.Matcher] = append(hooksByMatcher[hook.Matcher], hook)
		}

		// Build matcher entries (sorted for deterministic output)
		var matchers []string
		for matcher := range hooksByMatcher {
			matchers = append(matchers, matcher)
		}
		sort.Strings(matchers)

		for _, matcher := range matchers {
			matcherHooks := hooksByMatcher[matcher]
			var hookCmds []hookJSON
			for _, hook := range matcherHooks {
				cmd := hookJSON{
					Type:    hook.Type,
					Command: hook.Command,
					Prompt:  hook.Prompt,
					Timeout: hook.Timeout,
				}
				hookCmds = append(hookCmds, cmd)
			}
			settings.Hooks[eventName] = append(settings.Hooks[eventName], hookMatcherJSON{
				Matcher: matcher,
				Hooks:   hookCmds,
			})
		}
	}

	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling settings: %w", err)
	}

	// Add trailing newline for Unix conventions
	data = append(data, '\n')

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing settings file: %w", err)
	}

	return nil
}

// MergeInto merges new hooks into an existing settings file.
// Preserves existing entries, adds new entries.
// Creates the file if it doesn't exist.
// Returns conflicts when hooks might override existing ones.
func MergeInto(path string, newHooks []plugin.Hook) ([]Conflict, error) {
	existing, err := ReadSettingsFile(path)
	if err != nil {
		return nil, err
	}

	var conflicts []Conflict

	// Build a map of existing hooks by event+matcher+command
	type hookKey struct {
		event   string
		matcher string
		command string
		prompt  string
	}
	existingMap := make(map[hookKey]plugin.Hook)
	for _, hook := range existing {
		key := hookKey{
			event:   hook.Event,
			matcher: hook.Matcher,
			command: hook.Command,
			prompt:  hook.Prompt,
		}
		existingMap[key] = hook
	}

	// Check for conflicts and add new hooks
	for _, hook := range newHooks {
		key := hookKey{
			event:   hook.Event,
			matcher: hook.Matcher,
			command: hook.Command,
			prompt:  hook.Prompt,
		}
		if existingHook, exists := existingMap[key]; exists {
			// Same hook already exists, no need to add
			// Check if configs differ (only timeout can differ for same command)
			if existingHook.Timeout != hook.Timeout {
				conflicts = append(conflicts, Conflict{
					Event:   hook.Event,
					Matcher: hook.Matcher,
					OldHook: existingHook,
					NewHook: hook,
				})
			}
			// Update with new values
			existingMap[key] = hook
		} else {
			// New hook
			existingMap[key] = hook
		}
	}

	// Convert map to slice
	result := make([]plugin.Hook, 0, len(existingMap))
	for _, hook := range existingMap {
		result = append(result, hook)
	}

	// Sort for deterministic output
	sort.Slice(result, func(i, j int) bool {
		if result[i].Event != result[j].Event {
			return result[i].Event < result[j].Event
		}
		if result[i].Matcher != result[j].Matcher {
			return result[i].Matcher < result[j].Matcher
		}
		return result[i].Command < result[j].Command
	})

	if err := WriteSettingsFile(path, result); err != nil {
		return nil, err
	}

	return conflicts, nil
}

// ToJSON converts hooks to a JSON byte slice suitable for stdout output.
func ToJSON(hooks []plugin.Hook) ([]byte, error) {
	settings := settingsJSON{
		Hooks: make(map[string][]hookMatcherJSON),
	}

	// Group hooks by event name
	hooksByEvent := make(map[string][]plugin.Hook)
	for _, hook := range hooks {
		hooksByEvent[hook.Event] = append(hooksByEvent[hook.Event], hook)
	}

	// Convert to settings JSON structure
	for eventName, eventHooks := range hooksByEvent {
		// Group by matcher within each event
		hooksByMatcher := make(map[string][]plugin.Hook)
		for _, hook := range eventHooks {
			hooksByMatcher[hook.Matcher] = append(hooksByMatcher[hook.Matcher], hook)
		}

		// Build matcher entries
		for matcher, matcherHooks := range hooksByMatcher {
			var hookCmds []hookJSON
			for _, hook := range matcherHooks {
				cmd := hookJSON{
					Type:    hook.Type,
					Command: hook.Command,
					Prompt:  hook.Prompt,
					Timeout: hook.Timeout,
				}
				hookCmds = append(hookCmds, cmd)
			}
			settings.Hooks[eventName] = append(settings.Hooks[eventName], hookMatcherJSON{
				Matcher: matcher,
				Hooks:   hookCmds,
			})
		}
	}

	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshaling hooks to JSON: %w", err)
	}

	// Add trailing newline
	data = append(data, '\n')

	return data, nil
}
