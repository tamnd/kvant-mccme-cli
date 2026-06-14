package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) issuesCmd() *cobra.Command {
	var year int
	cmd := &cobra.Command{
		Use:   "issues",
		Short: "List all issues in the Kvant journal archive",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			issues, err := a.client.Issues(cmd.Context())
			if err != nil {
				return mapFetchErr(err)
			}
			if year > 0 {
				filtered := issues[:0]
				for _, iss := range issues {
					if iss.Year == year {
						filtered = append(filtered, iss)
					}
				}
				issues = filtered
				// Re-assign ranks after filtering.
				for i := range issues {
					issues[i].Rank = i + 1
				}
			}
			n := len(issues)
			if lim := a.effectiveLimit(0); lim > 0 && lim < n {
				issues = issues[:lim]
				n = lim
			}
			return a.renderOrEmpty(issues, n)
		},
	}
	cmd.Flags().IntVarP(&year, "year", "y", 0, "filter to a specific year (e.g. 1985)")
	return cmd
}
