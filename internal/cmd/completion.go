package cmd

import "github.com/spf13/cobra"

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate shell completion scripts",
	Long: `Generate shell completion scripts for skill-keeper.

To load completions:

Bash:
  $ source <(skill-keeper completion bash)

  # To load completions for each session, execute once:
  # Linux:
  $ skill-keeper completion bash > /etc/bash_completion.d/skill-keeper
  # macOS:
  $ skill-keeper completion bash > $(brew --prefix)/etc/bash_completion.d/skill-keeper

Zsh:
  # If shell completion is not already enabled in your environment,
  # you will need to enable it. You can execute the following once:
  $ echo "autoload -U compinit; compinit" >> ~/.zshrc

  # To load completions for each session, execute once:
  $ skill-keeper completion zsh > "${fpath[1]}/_skill-keeper"

  # You will need to start a new shell for this setup to take effect.

Fish:
  $ skill-keeper completion fish | source

  # To load completions for each session, execute once:
  $ skill-keeper completion fish > ~/.config/fish/completions/skill-keeper.fish

PowerShell:
  PS> skill-keeper completion powershell | Out-String | Invoke-Expression

  # To load completions for every new session, run:
  PS> skill-keeper completion powershell > skill-keeper.ps1
  # and source this file from your PowerShell profile.
`,
	Example: `  skill-keeper completion bash
  skill-keeper completion zsh
  skill-keeper completion fish`,
	Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
	RunE:      runCompletion,
}

func init() {
	rootCmd.AddCommand(completionCmd)
}

func runCompletion(cmd *cobra.Command, args []string) error {
	out := cmd.OutOrStdout()
	switch args[0] {
	case "bash":
		return cmd.Root().GenBashCompletion(out)
	case "zsh":
		return cmd.Root().GenZshCompletion(out)
	case "fish":
		return cmd.Root().GenFishCompletion(out, true)
	case "powershell":
		return cmd.Root().GenPowerShellCompletionWithDesc(out)
	}
	return nil
}
