package cmd

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/geowa4/skill-keeper/internal/mcp"
	"github.com/geowa4/skill-keeper/internal/output"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/spf13/cobra"
)

var mcpAddCmd = &cobra.Command{
	Use:   "add [name]",
	Short: "Add a new MCP server configuration",
	Long:  "Interactively add or update an MCP server configuration in the user config file.",
	Example: `  skill-keeper mcp add
  skill-keeper mcp add my-server
  skill-keeper mcp add my-server --type stdio --command npx --args "-y @modelcontextprotocol/server-github"
  skill-keeper mcp add context7 --type http --url https://mcp.context7.com/mcp`,
	Args: cobra.MaximumNArgs(1),
	RunE: runMCPAdd,
}

func init() {
	mcpAddCmd.Flags().String("type", "", "Transport type (stdio, http, sse)")
	mcpAddCmd.Flags().String("command", "", "Command for stdio transport")
	mcpAddCmd.Flags().String("args", "", "Space-separated arguments for stdio transport")
	mcpAddCmd.Flags().String("url", "", "URL for http/sse transport")
	mcpAddCmd.Flags().StringSlice("header", nil, "Headers for http/sse (KEY=VALUE, can be repeated)")
	mcpAddCmd.Flags().StringSlice("env", nil, "Environment variables (KEY=VALUE, can be repeated)")
	mcpAddCmd.Flags().Bool("force", false, "Overwrite existing server without prompting")
	mcpCmd.AddCommand(mcpAddCmd)
}

func runMCPAdd(cmd *cobra.Command, args []string) error {
	if !output.IsInteractive() {
		return fmt.Errorf("interactive mode required for mcp add")
	}

	// Get flags
	nameArg := ""
	if len(args) > 0 {
		nameArg = args[0]
	}
	typeFlag, _ := cmd.Flags().GetString("type")
	commandFlag, _ := cmd.Flags().GetString("command")
	argsFlag, _ := cmd.Flags().GetString("args")
	urlFlag, _ := cmd.Flags().GetString("url")
	headerFlags, _ := cmd.Flags().GetStringSlice("header")
	envFlags, _ := cmd.Flags().GetStringSlice("env")
	forceFlag, _ := cmd.Flags().GetBool("force")

	name := nameArg
	serverType := typeFlag

	// Form 1: Basic info (name and type) if not provided via flags
	if name == "" || serverType == "" {
		if err := runBasicInfoForm(&name, &serverType); err != nil {
			if err == huh.ErrUserAborted {
				return nil
			}
			return err
		}
	}

	// Check for existing server
	existingServers, err := mcp.LoadUserMCPServers()
	if err != nil {
		return fmt.Errorf("loading existing servers: %w", err)
	}

	var existingServer *plugin.MCPServer
	for _, s := range existingServers {
		if s.Name == name {
			existingServer = &s
			break
		}
	}

	if existingServer != nil && !forceFlag {
		confirm := false
		form := huh.NewForm(
			huh.NewGroup(
				huh.NewConfirm().
					Title(fmt.Sprintf("Server %q already exists. Overwrite?", name)).
					Description(formatServerDescription(*existingServer)).
					Value(&confirm),
			),
		)
		if err := form.Run(); err != nil {
			if err == huh.ErrUserAborted {
				return nil
			}
			return err
		}
		if !confirm {
			fmt.Println("Cancelled.")
			return nil
		}
	}

	// Build server from flags or run form 2
	server := plugin.MCPServer{
		Name:   name,
		Type:   plugin.MCPServerType(serverType),
		Source: "user",
	}

	// Check if we have enough from flags to skip form 2
	hasEnoughFlags := false
	switch plugin.MCPServerType(serverType) {
	case plugin.MCPServerTypeStdio:
		if commandFlag != "" {
			hasEnoughFlags = true
			server.Command = commandFlag
			server.Args = parseArgs(argsFlag)
			server.Env = parseKeyValueSlice(envFlags)
		}
	case plugin.MCPServerTypeHTTP, plugin.MCPServerTypeSSE:
		if urlFlag != "" {
			hasEnoughFlags = true
			server.URL = urlFlag
			server.Headers = parseKeyValueSlice(headerFlags)
			server.Env = parseKeyValueSlice(envFlags)
		}
	}

	if !hasEnoughFlags {
		if err := runTransportForm(&server); err != nil {
			if err == huh.ErrUserAborted {
				return nil
			}
			return err
		}
	}

	// Save the server
	replaced, err := mcp.AddUserMCPServer(server)
	if err != nil {
		return fmt.Errorf("saving server: %w", err)
	}

	if replaced {
		fmt.Printf("Server %q updated in %s\n", name, mcp.UserMCPServersPath())
	} else {
		fmt.Printf("Server %q added to %s\n", name, mcp.UserMCPServersPath())
	}

	return nil
}

func runBasicInfoForm(name, serverType *string) error {
	typeOptions := []huh.Option[string]{
		huh.NewOption("stdio - Local command execution", "stdio"),
		huh.NewOption("http - HTTP transport", "http"),
		huh.NewOption("sse - Server-Sent Events", "sse"),
	}

	// Pre-select if type was provided
	selectedType := *serverType
	if selectedType == "" {
		selectedType = "stdio"
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Server name").
				Placeholder("my-mcp-server").
				Value(name).
				Validate(func(s string) error {
					if s == "" {
						return fmt.Errorf("server name is required")
					}
					return nil
				}),
			huh.NewSelect[string]().
				Title("Transport type").
				Options(typeOptions...).
				Value(&selectedType),
		).Title("Add MCP Server"),
	)

	if err := form.Run(); err != nil {
		return err
	}

	*serverType = selectedType
	return nil
}

func runTransportForm(server *plugin.MCPServer) error {
	switch server.Type {
	case plugin.MCPServerTypeStdio:
		return runStdioForm(server)
	case plugin.MCPServerTypeHTTP, plugin.MCPServerTypeSSE:
		return runHTTPForm(server)
	default:
		return fmt.Errorf("unknown transport type: %s", server.Type)
	}
}

func runStdioForm(server *plugin.MCPServer) error {
	var command, argsStr, envStr string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Command").
				Description("The command to execute").
				Placeholder("npx").
				Value(&command).
				Validate(func(s string) error {
					if s == "" {
						return fmt.Errorf("command is required")
					}
					return nil
				}),
			huh.NewInput().
				Title("Arguments").
				Description("Space-separated arguments").
				Placeholder("-y @modelcontextprotocol/server-github").
				Value(&argsStr),
			huh.NewText().
				Title("Environment variables").
				Description("KEY=VALUE pairs, one per line").
				Placeholder("GITHUB_TOKEN=your-token").
				Value(&envStr),
		).Title(fmt.Sprintf("Configure %s (stdio)", server.Name)),
	)

	if err := form.Run(); err != nil {
		return err
	}

	server.Command = command
	server.Args = parseArgs(argsStr)
	server.Env = parseKeyValuePairs(envStr)

	return nil
}

func runHTTPForm(server *plugin.MCPServer) error {
	var serverURL, headersStr, envStr string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("URL").
				Description("HTTP endpoint URL").
				Placeholder("https://api.example.com/mcp").
				Value(&serverURL).
				Validate(validateURL),
			huh.NewText().
				Title("Headers").
				Description("KEY=VALUE pairs, one per line").
				Placeholder("Authorization=Bearer token").
				Value(&headersStr),
			huh.NewText().
				Title("Environment variables").
				Description("KEY=VALUE pairs, one per line").
				Placeholder("API_KEY=your-key").
				Value(&envStr),
		).Title(fmt.Sprintf("Configure %s (%s)", server.Name, server.Type)),
	)

	if err := form.Run(); err != nil {
		return err
	}

	server.URL = serverURL
	server.Headers = parseKeyValuePairs(headersStr)
	server.Env = parseKeyValuePairs(envStr)

	return nil
}

// parseArgs splits a space-separated string into arguments.
// Returns nil if the input is empty.
func parseArgs(input string) []string {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil
	}
	return strings.Fields(input)
}

// parseKeyValuePairs parses newline-separated KEY=VALUE pairs into a map.
// Returns nil if the input is empty or has no valid pairs.
func parseKeyValuePairs(input string) map[string]string {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil
	}

	result := make(map[string]string)
	lines := strings.Split(input, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			if key != "" {
				result[key] = value
			}
		}
	}

	if len(result) == 0 {
		return nil
	}
	return result
}

// parseKeyValueSlice parses a slice of KEY=VALUE strings into a map.
// Returns nil if the input is empty or has no valid pairs.
func parseKeyValueSlice(input []string) map[string]string {
	if len(input) == 0 {
		return nil
	}

	result := make(map[string]string)
	for _, item := range input {
		parts := strings.SplitN(item, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			if key != "" {
				result[key] = value
			}
		}
	}

	if len(result) == 0 {
		return nil
	}
	return result
}

// validateURL checks that the string is a valid HTTP or HTTPS URL.
func validateURL(s string) error {
	if s == "" {
		return fmt.Errorf("URL is required")
	}
	u, err := url.Parse(s)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("URL must start with http:// or https://")
	}
	if u.Host == "" {
		return fmt.Errorf("URL must have a host")
	}
	return nil
}

// formatServerDescription returns a human-readable description of a server.
func formatServerDescription(s plugin.MCPServer) string {
	switch s.Type {
	case plugin.MCPServerTypeStdio:
		desc := fmt.Sprintf("Type: stdio\nCommand: %s", s.Command)
		if len(s.Args) > 0 {
			desc += fmt.Sprintf("\nArgs: %s", strings.Join(s.Args, " "))
		}
		return desc
	case plugin.MCPServerTypeHTTP, plugin.MCPServerTypeSSE:
		return fmt.Sprintf("Type: %s\nURL: %s", s.Type, s.URL)
	default:
		return fmt.Sprintf("Type: %s", s.Type)
	}
}
