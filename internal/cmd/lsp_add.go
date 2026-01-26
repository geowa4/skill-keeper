package cmd

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/geowa4/skill-keeper/internal/lsp"
	"github.com/geowa4/skill-keeper/internal/output"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/spf13/cobra"
)

var lspAddCmd = &cobra.Command{
	Use:   "add [name]",
	Short: "Add a new LSP server configuration",
	Long:  "Interactively add or update an LSP server configuration in the user config file.",
	Example: `  skill-keeper lsp add
  skill-keeper lsp add my-lsp
  skill-keeper lsp add go --command gopls --ext-lang ".go=go"
  skill-keeper lsp add typescript --command typescript-language-server --args "--stdio" --ext-lang ".ts=typescript" --ext-lang ".tsx=typescriptreact"`,
	Args: cobra.MaximumNArgs(1),
	RunE: runLSPAdd,
}

func init() {
	lspAddCmd.Flags().String("transport", "", "Transport type (stdio or socket)")
	lspAddCmd.Flags().String("command", "", "LSP server command")
	lspAddCmd.Flags().String("args", "", "Space-separated arguments")
	lspAddCmd.Flags().StringSlice("ext-lang", nil, "Extension to language mapping (.EXT=LANG, can be repeated)")
	lspAddCmd.Flags().StringSlice("env", nil, "Environment variables (KEY=VALUE, can be repeated)")
	lspAddCmd.Flags().Bool("force", false, "Overwrite existing server without prompting")
	lspCmd.AddCommand(lspAddCmd)
}

func runLSPAdd(cmd *cobra.Command, args []string) error {
	if !output.IsInteractive() {
		return fmt.Errorf("interactive mode required for lsp add")
	}

	// Get flags
	nameArg := ""
	if len(args) > 0 {
		nameArg = args[0]
	}
	transportFlag, _ := cmd.Flags().GetString("transport")
	commandFlag, _ := cmd.Flags().GetString("command")
	argsFlag, _ := cmd.Flags().GetString("args")
	extLangFlags, _ := cmd.Flags().GetStringSlice("ext-lang")
	envFlags, _ := cmd.Flags().GetStringSlice("env")
	forceFlag, _ := cmd.Flags().GetBool("force")

	name := nameArg
	transport := transportFlag

	// Form 1: Basic info (name and transport) if not provided via flags
	if name == "" || transport == "" {
		if err := runLSPBasicInfoForm(&name, &transport); err != nil {
			if err == huh.ErrUserAborted {
				return nil
			}
			return err
		}
	}

	// Check for existing server
	existingServers, err := lsp.LoadUserLSPServers()
	if err != nil {
		return fmt.Errorf("loading existing servers: %w", err)
	}

	var existingServer *plugin.LSPServer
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
					Description(formatLSPServerDescription(*existingServer)).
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
	server := plugin.LSPServer{
		Name:      name,
		Transport: transport,
		Source:    "user",
	}

	// Check if we have enough from flags to skip form 2
	hasEnoughFlags := false
	if commandFlag != "" && len(extLangFlags) > 0 {
		hasEnoughFlags = true
		server.Command = commandFlag
		server.Args = parseArgs(argsFlag)
		server.ExtensionToLanguage = parseExtLangSlice(extLangFlags)
		server.Env = parseKeyValueSlice(envFlags)
	}

	if !hasEnoughFlags {
		if err := runLSPConfigForm(&server); err != nil {
			if err == huh.ErrUserAborted {
				return nil
			}
			return err
		}
	}

	// Save the server
	replaced, err := lsp.AddUserLSPServer(server)
	if err != nil {
		return fmt.Errorf("saving server: %w", err)
	}

	if replaced {
		fmt.Printf("Server %q updated in %s\n", name, lsp.UserLSPServersPath())
	} else {
		fmt.Printf("Server %q added to %s\n", name, lsp.UserLSPServersPath())
	}

	return nil
}

func runLSPBasicInfoForm(name, transport *string) error {
	transportOptions := []huh.Option[string]{
		huh.NewOption("stdio - Standard input/output (default)", "stdio"),
		huh.NewOption("socket - TCP socket", "socket"),
	}

	// Pre-select if transport was provided
	selectedTransport := *transport
	if selectedTransport == "" {
		selectedTransport = "stdio"
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Server name").
				Placeholder("go").
				Value(name).
				Validate(func(s string) error {
					if s == "" {
						return fmt.Errorf("server name is required")
					}
					return nil
				}),
			huh.NewSelect[string]().
				Title("Transport type").
				Options(transportOptions...).
				Value(&selectedTransport),
		).Title("Add LSP Server"),
	)

	if err := form.Run(); err != nil {
		return err
	}

	*transport = selectedTransport
	return nil
}

func runLSPConfigForm(server *plugin.LSPServer) error {
	var command, argsStr, extLangStr, envStr string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Command").
				Description("The LSP server command to execute").
				Placeholder("gopls").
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
				Placeholder("serve -rpc.trace").
				Value(&argsStr),
			huh.NewText().
				Title("Extension to language mappings").
				Description(".EXT=LANG pairs, one per line (at least one required)").
				Placeholder(".go=go\n.mod=gomod").
				Value(&extLangStr).
				Validate(func(s string) error {
					pairs := parseExtLangPairs(s)
					if len(pairs) == 0 {
						return fmt.Errorf("at least one extension mapping is required")
					}
					return nil
				}),
			huh.NewText().
				Title("Environment variables").
				Description("KEY=VALUE pairs, one per line").
				Placeholder("GOPATH=/home/user/go").
				Value(&envStr),
		).Title(fmt.Sprintf("Configure %s (%s)", server.Name, server.Transport)),
	)

	if err := form.Run(); err != nil {
		return err
	}

	server.Command = command
	server.Args = parseArgs(argsStr)
	server.ExtensionToLanguage = parseExtLangPairs(extLangStr)
	server.Env = parseKeyValuePairs(envStr)

	return nil
}

// parseExtLangSlice parses a slice of .EXT=LANG strings into a map.
// Returns nil if the input is empty or has no valid pairs.
func parseExtLangSlice(input []string) map[string]string {
	if len(input) == 0 {
		return nil
	}

	result := make(map[string]string)
	for _, item := range input {
		parts := strings.SplitN(item, "=", 2)
		if len(parts) == 2 {
			ext := strings.TrimSpace(parts[0])
			lang := strings.TrimSpace(parts[1])
			if ext != "" && lang != "" {
				result[ext] = lang
			}
		}
	}

	if len(result) == 0 {
		return nil
	}
	return result
}

// parseExtLangPairs parses newline-separated .EXT=LANG pairs into a map.
// Returns nil if the input is empty or has no valid pairs.
func parseExtLangPairs(input string) map[string]string {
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
			ext := strings.TrimSpace(parts[0])
			lang := strings.TrimSpace(parts[1])
			if ext != "" && lang != "" {
				result[ext] = lang
			}
		}
	}

	if len(result) == 0 {
		return nil
	}
	return result
}

// formatLSPServerDescription returns a human-readable description of an LSP server.
func formatLSPServerDescription(s plugin.LSPServer) string {
	transport := s.Transport
	if transport == "" {
		transport = "stdio"
	}
	desc := fmt.Sprintf("Transport: %s\nCommand: %s", transport, s.Command)
	if len(s.Args) > 0 {
		desc += fmt.Sprintf("\nArgs: %s", strings.Join(s.Args, " "))
	}
	if len(s.ExtensionToLanguage) > 0 {
		var mappings []string
		for ext, lang := range s.ExtensionToLanguage {
			mappings = append(mappings, fmt.Sprintf("%s=%s", ext, lang))
		}
		desc += fmt.Sprintf("\nExtensions: %s", strings.Join(mappings, ", "))
	}
	return desc
}
