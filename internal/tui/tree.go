package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// SelectionState represents the selection state of a tree node.
type SelectionState int

const (
	Unselected SelectionState = iota
	Selected
	Partial
)

// NodeType represents the type of a tree node.
type NodeType int

const (
	NodeTypeRepo NodeType = iota
	NodeTypePlugin
	NodeTypeCategory // "Skills", "Commands", "Agents", "Hooks", "MCP Servers", or "LSP Servers"
	NodeTypeSkill
	NodeTypeCommand
	NodeTypeMCPServer
	NodeTypeAgent
	NodeTypeHook
	NodeTypeLSPServer
)

// TreeNode represents a node in the skill tree hierarchy.
type TreeNode struct {
	Name     string
	Children []*TreeNode
	Expanded bool
	Selected SelectionState
	NodeType NodeType

	// Leaf node metadata (only set for skill/command nodes)
	ItemPath   string // Absolute path to skill directory or command file
	RepoName   string // Repository name
	PluginName string // Plugin name
}

// IsLeaf returns true if the node has no children.
func (n *TreeNode) IsLeaf() bool {
	return len(n.Children) == 0
}

// TreeModel is the Bubble Tea model for tree selection.
type TreeModel struct {
	root     []*TreeNode // Top-level nodes (repositories)
	cursor   int         // Index into the flattened visible list
	visible  []*visibleNode
	quitting bool
	confirmed bool
}

// visibleNode pairs a TreeNode with its depth for rendering.
type visibleNode struct {
	node  *TreeNode
	depth int
}

// NewTreeModel creates a new tree selection model.
func NewTreeModel(roots []*TreeNode) TreeModel {
	m := TreeModel{root: roots}
	m.rebuildVisible()
	return m
}

// Init implements tea.Model.
func (m TreeModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m TreeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m TreeModel) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case isQuit(msg):
		m.quitting = true
		m.deselectAll()
		return m, tea.Quit

	case isConfirm(msg):
		m.confirmed = true
		return m, tea.Quit

	case isUp(msg):
		if m.cursor > 0 {
			m.cursor--
		}

	case isDown(msg):
		if m.cursor < len(m.visible)-1 {
			m.cursor++
		}

	case isExpand(msg):
		if m.cursor < len(m.visible) {
			node := m.visible[m.cursor].node
			if !node.IsLeaf() {
				node.Expanded = true
				m.rebuildVisible()
			}
		}

	case isCollapse(msg):
		if m.cursor < len(m.visible) {
			node := m.visible[m.cursor].node
			if !node.IsLeaf() && node.Expanded {
				node.Expanded = false
				m.rebuildVisible()
			} else {
				// Move to parent
				m.moveToParent()
			}
		}

	case isToggle(msg):
		if m.cursor < len(m.visible) {
			node := m.visible[m.cursor].node
			m.toggleNode(node)
			m.updateParentStates()
		}

	case isSelectAll(msg):
		if m.cursor < len(m.visible) {
			node := m.visible[m.cursor].node
			if !node.IsLeaf() {
				// Toggle all children based on current state
				if node.Selected == Selected {
					m.setNodeState(node, Unselected)
				} else {
					m.setNodeState(node, Selected)
				}
				m.updateParentStates()
			}
		}
	}

	return m, nil
}

// View implements tea.Model.
func (m TreeModel) View() string {
	if m.quitting && !m.confirmed {
		return ""
	}

	var b strings.Builder

	b.WriteString(titleStyle.Render("Select items (Space to toggle, Enter to confirm)"))
	b.WriteString("\n\n")

	for i, vn := range m.visible {
		line := m.renderNode(vn, i == m.cursor)
		b.WriteString(line)
		b.WriteString("\n")
	}

	items := m.SelectedItems()
	skillCount := len(items.Skills)
	commandCount := len(items.Commands)
	mcpCount := len(items.MCPServers)
	agentCount := len(items.Agents)
	hookCount := len(items.Hooks)
	lspCount := len(items.LSPServers)
	b.WriteString("\n")
	b.WriteString(statusStyle.Render(formatSelectionStatus(skillCount, commandCount, mcpCount, agentCount, hookCount, lspCount)))
	b.WriteString("\n\n")
	b.WriteString(helpStyle.Render("↑/k up • ↓/j down • →/l expand • ←/h collapse • space toggle • a select all • enter confirm • q quit"))

	return b.String()
}

func (m TreeModel) renderNode(vn *visibleNode, isCursor bool) string {
	node := vn.node
	indent := strings.Repeat("  ", vn.depth)

	// Expand indicator
	var expandIndicator string
	if node.IsLeaf() {
		expandIndicator = "  "
	} else if node.Expanded {
		expandIndicator = "▼ "
	} else {
		expandIndicator = "▶ "
	}

	// Selection checkbox
	var checkbox string
	switch node.Selected {
	case Selected:
		checkbox = selectedStyle.Render("[x]")
	case Partial:
		checkbox = partialStyle.Render("[-]")
	default:
		checkbox = "[ ]"
	}

	line := fmt.Sprintf("%s%s%s %s", indent, expandIndicator, checkbox, node.Name)

	if isCursor {
		line = cursorStyle.Render(line)
	}

	return line
}

// rebuildVisible rebuilds the flat list of visible nodes.
func (m *TreeModel) rebuildVisible() {
	m.visible = nil
	for _, node := range m.root {
		m.collectVisible(node, 0)
	}
	// Clamp cursor
	if m.cursor >= len(m.visible) {
		m.cursor = len(m.visible) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m *TreeModel) collectVisible(node *TreeNode, depth int) {
	m.visible = append(m.visible, &visibleNode{node: node, depth: depth})
	if node.Expanded {
		for _, child := range node.Children {
			m.collectVisible(child, depth+1)
		}
	}
}

// toggleNode toggles a node's selection state.
func (m *TreeModel) toggleNode(node *TreeNode) {
	if node.Selected == Selected {
		m.setNodeState(node, Unselected)
	} else {
		m.setNodeState(node, Selected)
	}
}

// setNodeState sets a node and all its descendants to the given state.
func (m *TreeModel) setNodeState(node *TreeNode, state SelectionState) {
	if node.IsLeaf() {
		node.Selected = state
	} else {
		node.Selected = state
		for _, child := range node.Children {
			m.setNodeState(child, state)
		}
	}
}

// updateParentStates recalculates parent selection states from leaf states.
func (m *TreeModel) updateParentStates() {
	for _, node := range m.root {
		m.computeParentState(node)
	}
}

func (m *TreeModel) computeParentState(node *TreeNode) SelectionState {
	if node.IsLeaf() {
		return node.Selected
	}

	allSelected := true
	anySelected := false

	for _, child := range node.Children {
		childState := m.computeParentState(child)
		if childState == Selected {
			anySelected = true
		} else if childState == Partial {
			anySelected = true
			allSelected = false
		} else {
			allSelected = false
		}
	}

	if allSelected && anySelected {
		node.Selected = Selected
	} else if anySelected {
		node.Selected = Partial
	} else {
		node.Selected = Unselected
	}

	return node.Selected
}

// moveToParent moves the cursor to the parent of the current node.
func (m *TreeModel) moveToParent() {
	if m.cursor >= len(m.visible) {
		return
	}
	currentDepth := m.visible[m.cursor].depth
	if currentDepth == 0 {
		return
	}
	// Walk backward to find the first node with a smaller depth
	for i := m.cursor - 1; i >= 0; i-- {
		if m.visible[i].depth < currentDepth {
			m.cursor = i
			return
		}
	}
}

// deselectAll deselects all nodes.
func (m *TreeModel) deselectAll() {
	for _, node := range m.root {
		m.setNodeState(node, Unselected)
	}
}

// SelectedCount returns the number of selected leaf nodes.
func (m TreeModel) SelectedCount() int {
	count := 0
	for _, node := range m.root {
		count += m.countSelected(node)
	}
	return count
}

func (m TreeModel) countSelected(node *TreeNode) int {
	if node.IsLeaf() {
		if node.Selected == Selected {
			return 1
		}
		return 0
	}
	count := 0
	for _, child := range node.Children {
		count += m.countSelected(child)
	}
	return count
}

// SelectedItems contains the selected skills, commands, agents, hooks, MCP servers, and LSP servers.
type SelectedItems struct {
	Skills     []*TreeNode
	Commands   []*TreeNode
	MCPServers []*TreeNode
	Agents     []*TreeNode
	Hooks      []*TreeNode
	LSPServers []*TreeNode
}

// SelectedItems returns the selected leaf nodes separated by type.
func (m TreeModel) SelectedItems() SelectedItems {
	items := SelectedItems{
		Skills:     []*TreeNode{},
		Commands:   []*TreeNode{},
		MCPServers: []*TreeNode{},
		Agents:     []*TreeNode{},
		Hooks:      []*TreeNode{},
		LSPServers: []*TreeNode{},
	}
	for _, node := range m.root {
		m.collectSelected(node, &items)
	}
	return items
}

// SelectedSkills returns the selected skill nodes (for backward compatibility).
func (m TreeModel) SelectedSkills() []*TreeNode {
	return m.SelectedItems().Skills
}

func (m TreeModel) collectSelected(node *TreeNode, items *SelectedItems) {
	if node.IsLeaf() {
		if node.Selected == Selected {
			switch node.NodeType {
			case NodeTypeCommand:
				items.Commands = append(items.Commands, node)
			case NodeTypeMCPServer:
				items.MCPServers = append(items.MCPServers, node)
			case NodeTypeAgent:
				items.Agents = append(items.Agents, node)
			case NodeTypeHook:
				items.Hooks = append(items.Hooks, node)
			case NodeTypeLSPServer:
				items.LSPServers = append(items.LSPServers, node)
			default:
				items.Skills = append(items.Skills, node)
			}
		}
		return
	}
	for _, child := range node.Children {
		m.collectSelected(child, items)
	}
}

// Confirmed returns true if the user pressed Enter to confirm.
func (m TreeModel) Confirmed() bool {
	return m.confirmed
}

func pluralS(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// formatSelectionStatus builds a status string showing counts of selected items.
func formatSelectionStatus(skillCount, commandCount, mcpCount, agentCount, hookCount, lspCount int) string {
	var parts []string
	if skillCount > 0 {
		parts = append(parts, fmt.Sprintf("%d skill%s", skillCount, pluralS(skillCount)))
	}
	if commandCount > 0 {
		parts = append(parts, fmt.Sprintf("%d command%s", commandCount, pluralS(commandCount)))
	}
	if agentCount > 0 {
		parts = append(parts, fmt.Sprintf("%d agent%s", agentCount, pluralS(agentCount)))
	}
	if hookCount > 0 {
		parts = append(parts, fmt.Sprintf("%d hook%s", hookCount, pluralS(hookCount)))
	}
	if mcpCount > 0 {
		parts = append(parts, fmt.Sprintf("%d MCP server%s", mcpCount, pluralS(mcpCount)))
	}
	if lspCount > 0 {
		parts = append(parts, fmt.Sprintf("%d LSP server%s", lspCount, pluralS(lspCount)))
	}

	totalCount := skillCount + commandCount + mcpCount + agentCount + hookCount + lspCount
	if totalCount == 0 {
		return "[0 items selected]"
	}

	// Join parts with commas
	result := "["
	for i, part := range parts {
		if i > 0 {
			result += ", "
		}
		result += part
	}
	result += " selected]"
	return result
}
