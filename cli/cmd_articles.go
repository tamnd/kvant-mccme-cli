package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) articlesCmd() *cobra.Command {
	var year, issue int
	cmd := &cobra.Command{
		Use:   "articles",
		Short: "List articles from a Kvant journal issue",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			articles, err := a.client.Articles(cmd.Context(), year, issue)
			if err != nil {
				return mapFetchErr(err)
			}
			n := len(articles)
			if lim := a.effectiveLimit(0); lim > 0 && lim < n {
				articles = articles[:lim]
				n = lim
			}
			return a.renderOrEmpty(articles, n)
		},
	}
	cmd.Flags().IntVarP(&year, "year", "y", 0, "4-digit year (e.g. 1970)")
	cmd.Flags().IntVarP(&issue, "issue", "i", 0, "issue number 1-12")
	_ = cmd.MarkFlagRequired("year")
	_ = cmd.MarkFlagRequired("issue")
	return cmd
}
