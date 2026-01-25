package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func testTree() []*TreeNode {
	return []*TreeNode{
		{
			Name:     "repo-a",
			Expanded: true,
			Children: []*TreeNode{
				{
					Name: "plugin-1",
					Children: []*TreeNode{
						{Name: "skill-x", NodeType: NodeTypeSkill, ItemPath: "/path/skill-x", RepoName: "repo-a", PluginName: "plugin-1"},
						{Name: "skill-y", NodeType: NodeTypeSkill, ItemPath: "/path/skill-y", RepoName: "repo-a", PluginName: "plugin-1"},
					},
				},
				{
					Name: "plugin-2",
					Children: []*TreeNode{
						{Name: "skill-z", NodeType: NodeTypeSkill, ItemPath: "/path/skill-z", RepoName: "repo-a", PluginName: "plugin-2"},
					},
				},
			},
		},
		{
			Name: "repo-b",
			Children: []*TreeNode{
				{
					Name: "plugin-3",
					Children: []*TreeNode{
						{Name: "skill-w", NodeType: NodeTypeSkill, ItemPath: "/path/skill-w", RepoName: "repo-b", PluginName: "plugin-3"},
					},
				},
			},
		},
	}
}

func keyMsg(key string) tea.Msg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
}

func keyType(t tea.KeyType) tea.Msg {
	return tea.KeyMsg{Type: t}
}

func TestNewTreeModel_InitialState(t *testing.T) {
	m := NewTreeModel(testTree())

	if m.cursor != 0 {
		t.Errorf("expected cursor at 0, got %d", m.cursor)
	}
	if m.Confirmed() {
		t.Error("expected not confirmed initially")
	}
	if m.SelectedCount() != 0 {
		t.Errorf("expected 0 selected, got %d", m.SelectedCount())
	}
}

func TestTreeModel_VisibleNodes(t *testing.T) {
	m := NewTreeModel(testTree())

	// repo-a is expanded, repo-b is not
	// visible: repo-a, plugin-1, plugin-2, repo-b
	if len(m.visible) != 4 {
		t.Errorf("expected 4 visible nodes, got %d", len(m.visible))
	}
	if m.visible[0].node.Name != "repo-a" {
		t.Errorf("expected first visible to be repo-a, got %s", m.visible[0].node.Name)
	}
	if m.visible[1].node.Name != "plugin-1" {
		t.Errorf("expected second visible to be plugin-1, got %s", m.visible[1].node.Name)
	}
}

func TestTreeModel_NavigateDown(t *testing.T) {
	m := NewTreeModel(testTree())

	result, _ := m.Update(keyMsg("j"))
	m = result.(TreeModel)

	if m.cursor != 1 {
		t.Errorf("expected cursor at 1, got %d", m.cursor)
	}
}

func TestTreeModel_NavigateUp(t *testing.T) {
	m := NewTreeModel(testTree())

	// Move down first
	result, _ := m.Update(keyMsg("j"))
	m = result.(TreeModel)

	result, _ = m.Update(keyMsg("k"))
	m = result.(TreeModel)

	if m.cursor != 0 {
		t.Errorf("expected cursor at 0, got %d", m.cursor)
	}
}

func TestTreeModel_NavigateUpAtTop(t *testing.T) {
	m := NewTreeModel(testTree())

	result, _ := m.Update(keyMsg("k"))
	m = result.(TreeModel)

	if m.cursor != 0 {
		t.Errorf("expected cursor to stay at 0, got %d", m.cursor)
	}
}

func TestTreeModel_NavigateDownAtBottom(t *testing.T) {
	m := NewTreeModel(testTree())

	// Move to last visible node
	for i := 0; i < 10; i++ {
		result, _ := m.Update(keyMsg("j"))
		m = result.(TreeModel)
	}

	if m.cursor != len(m.visible)-1 {
		t.Errorf("expected cursor at %d, got %d", len(m.visible)-1, m.cursor)
	}
}

func TestTreeModel_ExpandCollapse(t *testing.T) {
	m := NewTreeModel(testTree())

	// Move to plugin-1 (index 1)
	result, _ := m.Update(keyMsg("j"))
	m = result.(TreeModel)

	// Expand plugin-1
	result, _ = m.Update(keyMsg("l"))
	m = result.(TreeModel)

	if !m.visible[1].node.Expanded {
		t.Error("expected plugin-1 to be expanded")
	}
	// Should now see plugin-1's children (skill-x, skill-y)
	if len(m.visible) != 6 {
		t.Errorf("expected 6 visible after expand, got %d", len(m.visible))
	}

	// Collapse plugin-1
	result, _ = m.Update(keyMsg("h"))
	m = result.(TreeModel)

	if m.visible[1].node.Expanded {
		t.Error("expected plugin-1 to be collapsed")
	}
	if len(m.visible) != 4 {
		t.Errorf("expected 4 visible after collapse, got %d", len(m.visible))
	}
}

func TestTreeModel_ExpandLeafNoOp(t *testing.T) {
	m := NewTreeModel(testTree())

	// Move to plugin-1 (index 1), expand it
	result, _ := m.Update(keyMsg("j"))
	m = result.(TreeModel)
	result, _ = m.Update(keyMsg("l"))
	m = result.(TreeModel)

	// Move to skill-x (index 2)
	result, _ = m.Update(keyMsg("j"))
	m = result.(TreeModel)

	visibleBefore := len(m.visible)

	// Try to expand a leaf
	result, _ = m.Update(keyMsg("l"))
	m = result.(TreeModel)

	if len(m.visible) != visibleBefore {
		t.Error("expanding a leaf should not change visible nodes")
	}
}

func TestTreeModel_ToggleSelection(t *testing.T) {
	m := NewTreeModel(testTree())

	// Move to plugin-1, expand it
	result, _ := m.Update(keyMsg("j"))
	m = result.(TreeModel)
	result, _ = m.Update(keyMsg("l"))
	m = result.(TreeModel)

	// Move to skill-x
	result, _ = m.Update(keyMsg("j"))
	m = result.(TreeModel)

	// Toggle selection
	result, _ = m.Update(keyMsg(" "))
	m = result.(TreeModel)

	if m.SelectedCount() != 1 {
		t.Errorf("expected 1 selected, got %d", m.SelectedCount())
	}

	// Toggle again to deselect
	result, _ = m.Update(keyMsg(" "))
	m = result.(TreeModel)

	if m.SelectedCount() != 0 {
		t.Errorf("expected 0 selected, got %d", m.SelectedCount())
	}
}

func TestTreeModel_SelectParent(t *testing.T) {
	m := NewTreeModel(testTree())

	// Move to plugin-1 (index 1)
	result, _ := m.Update(keyMsg("j"))
	m = result.(TreeModel)

	// Toggle selection on parent (selects all children)
	result, _ = m.Update(keyMsg(" "))
	m = result.(TreeModel)

	if m.SelectedCount() != 2 {
		t.Errorf("expected 2 selected (all children of plugin-1), got %d", m.SelectedCount())
	}
}

func TestTreeModel_PartialSelection(t *testing.T) {
	m := NewTreeModel(testTree())

	// Expand plugin-1
	result, _ := m.Update(keyMsg("j"))
	m = result.(TreeModel)
	result, _ = m.Update(keyMsg("l"))
	m = result.(TreeModel)

	// Select only skill-x
	result, _ = m.Update(keyMsg("j"))
	m = result.(TreeModel)
	result, _ = m.Update(keyMsg(" "))
	m = result.(TreeModel)

	// Check parent is Partial
	plugin1 := m.visible[1].node
	if plugin1.Selected != Partial {
		t.Errorf("expected plugin-1 to be Partial, got %d", plugin1.Selected)
	}

	repoA := m.visible[0].node
	if repoA.Selected != Partial {
		t.Errorf("expected repo-a to be Partial, got %d", repoA.Selected)
	}
}

func TestTreeModel_SelectAll(t *testing.T) {
	m := NewTreeModel(testTree())

	// On repo-a (index 0), press 'a' to select all
	result, _ := m.Update(keyMsg("a"))
	m = result.(TreeModel)

	// Should select all 3 skills in repo-a (skill-x, skill-y, skill-z)
	if m.SelectedCount() != 3 {
		t.Errorf("expected 3 selected, got %d", m.SelectedCount())
	}
}

func TestTreeModel_SelectAllToggle(t *testing.T) {
	m := NewTreeModel(testTree())

	// Select all in repo-a
	result, _ := m.Update(keyMsg("a"))
	m = result.(TreeModel)

	// Press 'a' again to deselect all
	result, _ = m.Update(keyMsg("a"))
	m = result.(TreeModel)

	if m.SelectedCount() != 0 {
		t.Errorf("expected 0 selected after toggling off, got %d", m.SelectedCount())
	}
}

func TestTreeModel_CollapseMovesToParent(t *testing.T) {
	m := NewTreeModel(testTree())

	// Expand plugin-1
	result, _ := m.Update(keyMsg("j"))
	m = result.(TreeModel)
	result, _ = m.Update(keyMsg("l"))
	m = result.(TreeModel)

	// Move to skill-x (a leaf)
	result, _ = m.Update(keyMsg("j"))
	m = result.(TreeModel)

	if m.visible[m.cursor].node.Name != "skill-x" {
		t.Errorf("expected cursor on skill-x, got %s", m.visible[m.cursor].node.Name)
	}

	// Press h (collapse) on a leaf should move to parent
	result, _ = m.Update(keyMsg("h"))
	m = result.(TreeModel)

	if m.visible[m.cursor].node.Name != "plugin-1" {
		t.Errorf("expected cursor on plugin-1, got %s", m.visible[m.cursor].node.Name)
	}
}

func TestTreeModel_Confirm(t *testing.T) {
	m := NewTreeModel(testTree())

	// Select repo-a
	result, _ := m.Update(keyMsg(" "))
	m = result.(TreeModel)

	// Confirm
	result, cmd := m.Update(keyType(tea.KeyEnter))
	m = result.(TreeModel)

	if !m.Confirmed() {
		t.Error("expected confirmed after Enter")
	}
	if cmd == nil {
		t.Error("expected Quit cmd after confirm")
	}
}

func TestTreeModel_Quit(t *testing.T) {
	m := NewTreeModel(testTree())

	// Select something
	result, _ := m.Update(keyMsg(" "))
	m = result.(TreeModel)

	// Quit
	result, cmd := m.Update(keyMsg("q"))
	m = result.(TreeModel)

	if m.Confirmed() {
		t.Error("expected not confirmed after quit")
	}
	if cmd == nil {
		t.Error("expected Quit cmd after q")
	}
	// Should have deselected everything
	if m.SelectedCount() != 0 {
		t.Errorf("expected 0 selected after quit, got %d", m.SelectedCount())
	}
}

func TestTreeModel_SelectedSkills(t *testing.T) {
	m := NewTreeModel(testTree())

	// Expand plugin-1, select skill-x
	result, _ := m.Update(keyMsg("j"))
	m = result.(TreeModel)
	result, _ = m.Update(keyMsg("l"))
	m = result.(TreeModel)
	result, _ = m.Update(keyMsg("j"))
	m = result.(TreeModel)
	result, _ = m.Update(keyMsg(" "))
	m = result.(TreeModel)

	skills := m.SelectedSkills()
	if len(skills) != 1 {
		t.Fatalf("expected 1 selected skill, got %d", len(skills))
	}
	if skills[0].Name != "skill-x" {
		t.Errorf("expected skill-x, got %s", skills[0].Name)
	}
	if skills[0].ItemPath != "/path/skill-x" {
		t.Errorf("expected /path/skill-x, got %s", skills[0].ItemPath)
	}
}

func TestTreeModel_ArrowKeys(t *testing.T) {
	m := NewTreeModel(testTree())

	// Test arrow down
	result, _ := m.Update(keyType(tea.KeyDown))
	m = result.(TreeModel)
	if m.cursor != 1 {
		t.Errorf("expected cursor at 1 with arrow down, got %d", m.cursor)
	}

	// Test arrow up
	result, _ = m.Update(keyType(tea.KeyUp))
	m = result.(TreeModel)
	if m.cursor != 0 {
		t.Errorf("expected cursor at 0 with arrow up, got %d", m.cursor)
	}

	// Test arrow right (expand)
	result, _ = m.Update(keyType(tea.KeyDown))
	m = result.(TreeModel)
	result, _ = m.Update(keyType(tea.KeyRight))
	m = result.(TreeModel)
	if !m.visible[1].node.Expanded {
		t.Error("expected node expanded with arrow right")
	}

	// Test arrow left (collapse)
	result, _ = m.Update(keyType(tea.KeyLeft))
	m = result.(TreeModel)
	if m.visible[1].node.Expanded {
		t.Error("expected node collapsed with arrow left")
	}
}

func TestTreeModel_View(t *testing.T) {
	m := NewTreeModel(testTree())
	view := m.View()

	if view == "" {
		t.Error("expected non-empty view")
	}
	// Should contain the title
	if !containsStr(view, "Select skills to link") {
		t.Error("expected view to contain title")
	}
	// Should show selection count
	if !containsStr(view, "[0 skills selected]") {
		t.Error("expected view to contain selection count")
	}
}

func TestTreeModel_ViewSingularSkill(t *testing.T) {
	m := NewTreeModel(testTree())

	// Select one skill
	result, _ := m.Update(keyMsg("j"))
	m = result.(TreeModel)
	result, _ = m.Update(keyMsg("l"))
	m = result.(TreeModel)
	result, _ = m.Update(keyMsg("j"))
	m = result.(TreeModel)
	result, _ = m.Update(keyMsg(" "))
	m = result.(TreeModel)

	view := m.View()
	if !containsStr(view, "[1 skill selected]") {
		t.Error("expected singular 'skill' for count 1")
	}
}

func TestTreeModel_CtrlCQuits(t *testing.T) {
	m := NewTreeModel(testTree())

	result, cmd := m.Update(keyType(tea.KeyCtrlC))
	m = result.(TreeModel)

	if m.Confirmed() {
		t.Error("expected not confirmed after Ctrl+C")
	}
	if cmd == nil {
		t.Error("expected Quit cmd after Ctrl+C")
	}
}

func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && contains(s, substr))
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func testTreeWithCommands() []*TreeNode {
	return []*TreeNode{
		{
			Name:     "repo-a",
			NodeType: NodeTypeRepo,
			Expanded: true,
			Children: []*TreeNode{
				{
					Name:     "plugin-1",
					NodeType: NodeTypePlugin,
					Children: []*TreeNode{
						{
							Name:     "Skills",
							NodeType: NodeTypeCategory,
							Children: []*TreeNode{
								{Name: "skill-x", NodeType: NodeTypeSkill, ItemPath: "/path/skill-x", RepoName: "repo-a", PluginName: "plugin-1"},
								{Name: "skill-y", NodeType: NodeTypeSkill, ItemPath: "/path/skill-y", RepoName: "repo-a", PluginName: "plugin-1"},
							},
						},
						{
							Name:     "Commands",
							NodeType: NodeTypeCategory,
							Children: []*TreeNode{
								{Name: "cmd-a", NodeType: NodeTypeCommand, ItemPath: "/path/cmd-a.md", RepoName: "repo-a", PluginName: "plugin-1"},
								{Name: "cmd-b", NodeType: NodeTypeCommand, ItemPath: "/path/cmd-b.md", RepoName: "repo-a", PluginName: "plugin-1"},
							},
						},
					},
				},
			},
		},
	}
}

func TestTreeModel_SelectedItems(t *testing.T) {
	m := NewTreeModel(testTreeWithCommands())

	// Select all in repo-a to select everything
	result, _ := m.Update(keyMsg("a"))
	m = result.(TreeModel)

	items := m.SelectedItems()

	// Should have 2 skills and 2 commands
	if len(items.Skills) != 2 {
		t.Errorf("expected 2 skills selected, got %d", len(items.Skills))
		for i, s := range items.Skills {
			t.Logf("  Skill %d: %s (NodeType=%d)", i, s.Name, s.NodeType)
		}
	}
	if len(items.Commands) != 2 {
		t.Errorf("expected 2 commands selected, got %d", len(items.Commands))
		for i, c := range items.Commands {
			t.Logf("  Command %d: %s (NodeType=%d)", i, c.Name, c.NodeType)
		}
	}

	// Verify we have the right names
	if len(items.Skills) >= 2 {
		skillNames := []string{items.Skills[0].Name, items.Skills[1].Name}
		hasSkillX := false
		hasSkillY := false
		for _, name := range skillNames {
			if name == "skill-x" {
				hasSkillX = true
			}
			if name == "skill-y" {
				hasSkillY = true
			}
		}
		if !hasSkillX || !hasSkillY {
			t.Errorf("expected skills skill-x and skill-y, got %v", skillNames)
		}
	}

	if len(items.Commands) >= 2 {
		cmdNames := []string{items.Commands[0].Name, items.Commands[1].Name}
		hasCmdA := false
		hasCmdB := false
		for _, name := range cmdNames {
			if name == "cmd-a" {
				hasCmdA = true
			}
			if name == "cmd-b" {
				hasCmdB = true
			}
		}
		if !hasCmdA || !hasCmdB {
			t.Errorf("expected commands cmd-a and cmd-b, got %v", cmdNames)
		}
	}
}

func TestTreeModel_ViewWithCommands(t *testing.T) {
	m := NewTreeModel(testTreeWithCommands())

	// Navigate: repo-a (0) -> plugin-1 (1) -> Skills (2) -> skill-x (3)
	// Start at repo-a
	// Move down to plugin-1
	result, _ := m.Update(keyMsg("j"))
	m = result.(TreeModel)
	// Expand plugin-1 to see Skills and Commands
	result, _ = m.Update(keyMsg("l"))
	m = result.(TreeModel)
	// Move down to Skills
	result, _ = m.Update(keyMsg("j"))
	m = result.(TreeModel)
	// Expand Skills category
	result, _ = m.Update(keyMsg("l"))
	m = result.(TreeModel)
	// Move down to skill-x
	result, _ = m.Update(keyMsg("j"))
	m = result.(TreeModel)
	// Select skill-x
	result, _ = m.Update(keyMsg(" "))
	m = result.(TreeModel)

	// Now navigate to Commands
	// Current position is skill-x, move down to skill-y
	result, _ = m.Update(keyMsg("j"))
	m = result.(TreeModel)
	// Move down to Commands category
	result, _ = m.Update(keyMsg("j"))
	m = result.(TreeModel)
	// Expand Commands category
	result, _ = m.Update(keyMsg("l"))
	m = result.(TreeModel)
	// Move down to cmd-a
	result, _ = m.Update(keyMsg("j"))
	m = result.(TreeModel)
	// Select cmd-a
	result, _ = m.Update(keyMsg(" "))
	m = result.(TreeModel)

	view := m.View()
	// Should show "[1 skill, 1 command selected]"
	if !containsStr(view, "[1 skill, 1 command selected]") {
		t.Errorf("expected view to contain '[1 skill, 1 command selected]', got: %s", view)
	}
}

func TestTreeModel_ViewWithOnlySkills(t *testing.T) {
	m := NewTreeModel(testTree())

	// Select one skill
	result, _ := m.Update(keyMsg("j"))
	m = result.(TreeModel)
	result, _ = m.Update(keyMsg("l"))
	m = result.(TreeModel)
	result, _ = m.Update(keyMsg("j"))
	m = result.(TreeModel)
	result, _ = m.Update(keyMsg(" "))
	m = result.(TreeModel)

	view := m.View()
	// Should show "[1 skill selected]" (no commands)
	if !containsStr(view, "[1 skill selected]") {
		t.Errorf("expected view to contain '[1 skill selected]', got: %s", view)
	}
}

func TestTreeModel_NodeTypeDistinction(t *testing.T) {
	m := NewTreeModel(testTreeWithCommands())

	// Select all in repo-a
	result, _ := m.Update(keyMsg("a"))
	m = result.(TreeModel)

	items := m.SelectedItems()

	// Should have 2 skills and 2 commands
	if len(items.Skills) != 2 {
		t.Errorf("expected 2 skills, got %d", len(items.Skills))
	}
	if len(items.Commands) != 2 {
		t.Errorf("expected 2 commands, got %d", len(items.Commands))
	}

	// Verify all skills have NodeTypeSkill
	for _, skill := range items.Skills {
		if skill.NodeType != NodeTypeSkill {
			t.Errorf("expected NodeTypeSkill for %s, got %d", skill.Name, skill.NodeType)
		}
	}

	// Verify all commands have NodeTypeCommand
	for _, cmd := range items.Commands {
		if cmd.NodeType != NodeTypeCommand {
			t.Errorf("expected NodeTypeCommand for %s, got %d", cmd.Name, cmd.NodeType)
		}
	}
}
