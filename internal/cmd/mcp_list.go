package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/mcp"
	"github.com/geowa4/skill-keeper/internal/output"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/spf13/cobra"
)

var mcpListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available MCP servers",
	Long:  "List all available MCP servers from plugin repositories and user configuration.",
	Example: `  skill-keeper mcp list
  skill-keeper mcp list --json
  skill-keeper mcp list --source plugin
  skill-keeper mcp list --source user`,
	RunE: runMCPList,
}

func init() {
	mcpListCmd.Flags().Bool("json", false, "Output as JSON array")
	mcpListCmd.Flags().String("source", "", "Filter by source (plugin or user)")
	mcpCmd.AddCommand(mcpListCmd)
}

// mcpServerJSON is the JSON representation for mcp list output.
type mcpServerJSON struct {
	Name    string            `json:"name"`
	Type    string            `json:"type"`
	Source  string            `json:"source"`
	URL     string            `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Command string            `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

func runMCPList(cmd *cobra.Command, args []string) error {
	pluginsDir := config.PluginsDir()
	jsonFlag, _ := cmd.Flags().GetBool("json")
	sourceFilter, _ := cmd.Flags().GetString("source")

	servers, conflicts, err := mcp.LoadAllServers(pluginsDir)
	if err != nil {
		return fmt.Errorf("loading MCP servers: %w", err)
	}

	// Print conflict warnings to stderr
	for _, c := range conflicts {
		fmt.Fprintf(cmd.ErrOrStderr(), "Warning: server %q from %s overrides server from %s\n",
			c.Name, c.NewServer.Source, c.OldServer.Source)
	}

	// Apply source filter
	if sourceFilter != "" {
		servers = filterBySource(servers, sourceFilter)
	}

	// Sort servers by name for consistent output
	sort.Slice(servers, func(i, j int) bool {
		return servers[i].Name < servers[j].Name
	})

	w := cmd.OutOrStdout()

	if jsonFlag {
		return mcpListJSON(w, servers)
	}

	if output.IsInteractive() {
		return mcpListTree(w, servers)
	}

	return mcpListPlain(w, servers)
}

func filterBySource(servers []plugin.MCPServer, sourceFilter string) []plugin.MCPServer {
	var filtered []plugin.MCPServer
	for _, s := range servers {
		if sourceFilter == "user" && s.Source == "user" {
			filtered = append(filtered, s)
		} else if sourceFilter == "plugin" && strings.HasPrefix(s.Source, "plugin:") {
			filtered = append(filtered, s)
		}
	}
	return filtered
}

func mcpListJSON(w io.Writer, servers []plugin.MCPServer) error {
	items := make([]mcpServerJSON, 0, len(servers))
	for _, s := range servers {
		item := mcpServerJSON{
			Name:   s.Name,
			Type:   string(s.Type),
			Source: s.Source,
		}
		switch s.Type {
		case plugin.MCPServerTypeHTTP, plugin.MCPServerTypeSSE:
			item.URL = s.URL
			item.Headers = s.Headers
		case plugin.MCPServerTypeStdio:
			item.Command = s.Command
			item.Args = s.Args
		}
		if len(s.Env) > 0 {
			item.Env = s.Env
		}
		items = append(items, item)
	}

	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(w, string(data))
	return nil
}

func mcpListTree(w io.Writer, servers []plugin.MCPServer) error {
	if len(servers) == 0 {
		fmt.Fprintln(w, "No MCP servers found.")
		fmt.Fprintln(w, "Add servers via plugin repositories or ~/.config/skill-keeper/mcp-servers.yaml")
		return nil
	}

	// Group servers by source type for better display
	var pluginServers, userServers []plugin.MCPServer
	for _, s := range servers {
		if s.Source == "user" {
			userServers = append(userServers, s)
		} else {
			pluginServers = append(pluginServers, s)
		}
	}

	hasPlugin := len(pluginServers) > 0
	hasUser := len(userServers) > 0

	if hasPlugin {
		fmt.Fprintln(w, "Plugin Servers")
		for i, s := range pluginServers {
			isLast := i == len(pluginServers)-1 && !hasUser
			printServerTree(w, s, isLast)
		}
	}

	if hasUser {
		if hasPlugin {
			fmt.Fprintln(w)
		}
		fmt.Fprintln(w, "User Servers")
		for i, s := range userServers {
			isLast := i == len(userServers)-1
			printServerTree(w, s, isLast)
		}
	}

	return nil
}

func printServerTree(w io.Writer, s plugin.MCPServer, isLast bool) {
	prefix := "├── "
	if isLast {
		prefix = "└── "
	}

	// Build description
	var desc string
	switch s.Type {
	case plugin.MCPServerTypeHTTP, plugin.MCPServerTypeSSE:
		desc = fmt.Sprintf("[%s] %s", s.Type, s.URL)
	case plugin.MCPServerTypeStdio:
		desc = fmt.Sprintf("[stdio] %s", s.Command)
		if len(s.Args) > 0 {
			desc += " " + strings.Join(s.Args, " ")
		}
	default:
		desc = fmt.Sprintf("[%s]", s.Type)
	}

	if s.Source != "user" {
		// For plugin servers, show repo name
		repoName := strings.TrimPrefix(s.Source, "plugin:")
		fmt.Fprintf(w, "%s%s - %s (from %s)\n", prefix, s.Name, desc, repoName)
	} else {
		fmt.Fprintf(w, "%s%s - %s\n", prefix, s.Name, desc)
	}
}

func mcpListPlain(w io.Writer, servers []plugin.MCPServer) error {
	for _, s := range servers {
		var location string
		switch s.Type {
		case plugin.MCPServerTypeHTTP, plugin.MCPServerTypeSSE:
			location = s.URL
		case plugin.MCPServerTypeStdio:
			location = s.Command
		}
		// Format: name, type, source, location
		parts := []string{s.Name, string(s.Type), s.Source, location}
		fmt.Fprintln(w, strings.Join(parts, "\t"))
	}
	return nil
}
