package main

import (
	"context"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"lrc-translate/backend/internal/config"
	"lrc-translate/backend/internal/revise"
)

// checkTools gives each model a tiny revision and reports whether it used the
// tools, which the revision assistant needs.
func checkTools(ctx context.Context, o options, providers []config.AIProvider, stdout io.Writer) error {
	models := splitList(o.models)
	if len(models) == 0 {
		for _, p := range providers {
			models = append(models, p.Models...)
		}
	}
	request := revise.Request{
		Instruction: "Replace the word \"ocean\" with \"sea\".",
		Lines: []revise.Line{
			{ID: 1, Number: 1, Original: "海が見える", Translation: "I can see the ocean"},
			{ID: 2, Number: 2, Original: "風が吹く", Translation: "The wind is blowing"},
		},
	}

	t := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(t, "MODEL\tTOOL CALLING\tTIME\tNOTE")
	for _, model := range models {
		ctx, cancel := context.WithTimeout(ctx, o.timeout)
		start := time.Now()
		result, err := revise.Run(ctx, client(providers, model), request)
		cancel()
		verdict, note := "yes", fmt.Sprintf("%d proposal(s)", len(result.Proposals))
		if err != nil {
			verdict, note = "no", failure(err)
		}
		fmt.Fprintf(t, "%s\t%s\t%.1fs\t%s\n", model, verdict, time.Since(start).Seconds(), note)
	}
	return t.Flush()
}
