package main

import (
	"context"
	"fmt"
	"io"
	"text/tabwriter"

	"lrc-translate/backend/internal/evalset"
	"lrc-translate/backend/internal/llmprompt"
	"lrc-translate/backend/internal/openaicompat"
)

// measureReview shows the reviewer the reference translations with the songs'
// deliberate mistakes put in, and counts what it marks.
func measureReview(ctx context.Context, o options, ai *openaicompat.Client, songs []evalset.Song, stdout io.Writer) error {
	t := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintf(t, "Reviewer %s\n\nSONG\tMISTAKES FOUND\tGOOD LINES MARKED\tFAILURE\n", o.review)
	var found, mistakes, marked, good int
	for _, song := range songs {
		originals := make([]string, len(song.Lines))
		translations := make([]string, len(song.Lines))
		wrong := 0
		for i, l := range song.Lines {
			originals[i], translations[i] = l.Text, l.Reference
			if l.Mistake != "" {
				translations[i], wrong = l.Mistake, wrong+1
			}
		}

		ctx, cancel := context.WithTimeout(ctx, o.timeout)
		answer, err := ai.Complete(ctx, llmprompt.BuildReview(originals, translations, song.Source, song.Target,
			llmprompt.Hints{Title: song.Title, Artist: song.Artist}))
		cancel()
		var doubts []llmprompt.Doubt
		if err == nil {
			doubts, err = llmprompt.ParseReview(answer, len(originals))
		}
		if err != nil {
			fmt.Fprintf(t, "%s\t-\t-\t%s\n", song.ID, failure(err))
			continue
		}

		hit, falsely := 0, 0
		for _, d := range doubts {
			if song.Lines[d.Line-1].Mistake != "" {
				hit++
			} else {
				falsely++
			}
		}
		fmt.Fprintf(t, "%s\t%d of %d\t%d of %d\t\n", song.ID, hit, wrong, falsely, len(originals)-wrong)
		found, mistakes, marked, good = found+hit, mistakes+wrong, marked+falsely, good+len(originals)-wrong
	}
	fmt.Fprintf(t, "total\t%d of %d\t%d of %d\t\n", found, mistakes, marked, good)
	return t.Flush()
}
