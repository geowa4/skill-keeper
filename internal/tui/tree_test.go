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
						{Name: "skill-x", SkillPath: "/path/skill-x", RepoName: "repo-a", PluginName: "plugin-1"},
						{Name: "skill-y", SkillPath: "/path/skill-y", RepoName: "repo-a", PluginName: "plugin-1"},
					},
				},
				{
					Name: "plugin-2",
					Children: []*TreeNode{
						{Name: "skill-z", SkillPath: "/path/skill-z", RepoName: "repo-a", PluginName: "plugin-2"},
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
						{Name: "skill-w", SkillPath: "/path/skill-w", RepoName: "repo-b", PluginName: "plugin-3"},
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
	if skills[0].SkillPath != "/path/skill-x" {
		t.Errorf("expected /path/skill-x, got %s", skills[0].SkillPath)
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
