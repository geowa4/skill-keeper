package cmd

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/lsp"
	"github.com/geowa4/skill-keeper/internal/output"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/spf13/cobra"
)

var lspListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available LSP servers",
	Long:  "List all available LSP servers from plugin repositories and user configuration.",
	Example: `  skill-keeper lsp list
  skill-keeper lsp list --source plugin
  skill-keeper lsp list --source user`,
	RunE: runLSPList,
}

func init() {
	lspListCmd.Flags().String("source", "", "Filter by source (plugin or user)")
	lspCmd.AddCommand(lspListCmd)
}

func runLSPList(cmd *cobra.Command, args []string) error {
	pluginsDir := config.PluginsDir()
	sourceFilter, _ := cmd.Flags().GetString("source")

	servers, conflicts, err := lsp.LoadAllServers(pluginsDir)
	if err != nil {
		return fmt.Errorf("loading LSP servers: %w", err)
	}

	// Print conflict warnings to stderr
	for _, c := range conflicts {
		fmt.Fprintf(cmd.ErrOrStderr(), "Warning: server %q from %s overrides server from %s\n",
			c.Name, c.NewServer.Source, c.OldServer.Source)
	}

	// Apply source filter
	if sourceFilter != "" {
		servers = filterLSPBySource(servers, sourceFilter)
	}

	// Sort servers by name for consistent output
	sort.Slice(servers, func(i, j int) bool {
		return servers[i].Name < servers[j].Name
	})

	w := cmd.OutOrStdout()

	if output.IsInteractive() {
		return lspListTree(w, servers)
	}

	return lspListPlain(w, servers)
}

func filterLSPBySource(servers []plugin.LSPServer, sourceFilter string) []plugin.LSPServer {
	var filtered []plugin.LSPServer
	for _, s := range servers {
		if sourceFilter == "user" && s.Source == "user" {
			filtered = append(filtered, s)
		} else if sourceFilter == "plugin" && strings.HasPrefix(s.Source, "plugin:") {
			filtered = append(filtered, s)
		}
	}
	return filtered
}

func lspListTree(w io.Writer, servers []plugin.LSPServer) error {
	if len(servers) == 0 {
		fmt.Fprintln(w, "No LSP servers found.")
		fmt.Fprintln(w, "Add servers via plugin repositories or ~/.config/skill-keeper/lsp-servers.yaml")
		return nil
	}

	// Group servers by source type for better display
	var pluginServers, userServers []plugin.LSPServer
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
			printLSPServerTree(w, s, isLast)
		}
	}

	if hasUser {
		if hasPlugin {
			fmt.Fprintln(w)
		}
		fmt.Fprintln(w, "User Servers")
		for i, s := range userServers {
			isLast := i == len(userServers)-1
			printLSPServerTree(w, s, isLast)
		}
	}

	return nil
}

func printLSPServerTree(w io.Writer, s plugin.LSPServer, isLast bool) {
	prefix := "├── "
	if isLast {
		prefix = "└── "
	}

	// Build description
	transport := s.Transport
	if transport == "" {
		transport = "stdio"
	}
	desc := fmt.Sprintf("[%s] %s", transport, s.Command)
	if len(s.Args) > 0 {
		desc += " " + strings.Join(s.Args, " ")
	}

	if s.Source != "user" {
		// For plugin servers, show repo name
		repoName := strings.TrimPrefix(s.Source, "plugin:")
		fmt.Fprintf(w, "%s%s - %s (from %s)\n", prefix, s.Name, desc, repoName)
	} else {
		fmt.Fprintf(w, "%s%s - %s\n", prefix, s.Name, desc)
	}
}

func lspListPlain(w io.Writer, servers []plugin.LSPServer) error {
	for _, s := range servers {
		transport := s.Transport
		if transport == "" {
			transport = "stdio"
		}
		// Format: name, transport, source, command
		parts := []string{s.Name, transport, s.Source, s.Command}
		fmt.Fprintln(w, strings.Join(parts, "\t"))
	}
	return nil
}
