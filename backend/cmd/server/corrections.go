package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"gorm.io/gorm"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/retrieval"
)

const correctionsUsage = `Usage: server corrections <command>

  list                         corrections waiting for approval
  approve [-target xx] ID...   use these as examples for new translations
  approved                     what is approved now
  remove ID...                 stop using these

ID is the line ID shown by list. Nothing is approved by default.
See docs/operations.md.
`

// corrections runs the owner's command on the server (ADR-023). A correction is
// a line where the stored AI suggestion and the manual translation differ.
func corrections(main, logs *gorm.DB, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(correctionsUsage)
	}
	switch args[0] {
	case "list":
		return listCorrections(main, logs, out)
	case "approved":
		var rows []appdb.ApprovedCorrection
		if err := logs.Order("id asc").Find(&rows).Error; err != nil {
			return err
		}
		for _, r := range rows {
			fmt.Fprintf(out, "%d  %s>%s\n  line: %q\n  used: %q\n", r.LineID, r.SourceLang, r.TargetLang, r.Original, r.Translation)
		}
		fmt.Fprintf(out, "%d approved.\n", len(rows))
		return nil
	case "approve":
		flags := flag.NewFlagSet("approve", flag.ContinueOnError)
		flags.SetOutput(out)
		target := flags.String("target", "", "language of the translation, when the history does not say")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		ids, err := lineIDs(flags.Args())
		if err != nil {
			return err
		}
		// All or nothing, and nothing is reported before it is stored.
		var report strings.Builder
		if err := logs.Transaction(func(tx *gorm.DB) error {
			for _, id := range ids {
				if err := approve(main, tx, id, *target, &report); err != nil {
					return fmt.Errorf("line %d: %w", id, err)
				}
			}
			return nil
		}); err != nil {
			return err
		}
		_, err = io.WriteString(out, report.String())
		return err
	case "remove":
		ids, err := lineIDs(args[1:])
		if err != nil {
			return err
		}
		res := logs.Where("line_id IN ?", ids).Delete(&appdb.ApprovedCorrection{})
		if res.Error != nil {
			return res.Error
		}
		fmt.Fprintf(out, "%d removed.\n", res.RowsAffected)
		return nil
	}
	return errors.New(correctionsUsage)
}

func lineIDs(args []string) ([]uint, error) {
	if len(args) == 0 {
		return nil, errors.New("give at least one line ID")
	}
	ids := make([]uint, len(args))
	for i, a := range args {
		n, err := strconv.ParseUint(a, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("%q is not a line ID", a)
		}
		ids[i] = uint(n)
	}
	return ids, nil
}

func correctionQuery(main *gorm.DB) *gorm.DB {
	return main.Where("method = ? AND suggested_method = ? AND translation <> '' AND translation <> suggested_translation",
		appdb.MethodManual, appdb.MethodAI)
}

// pairOf is the language pair of a line, as translating would see it. The line
// does not store its target language, so it comes from the track's history and
// is empty when that is missing or names several.
func pairOf(main, logs *gorm.DB, trackID string) (source, target string, err error) {
	var track appdb.Track
	if err := main.Select("language").First(&track, "id = ?", trackID).Error; err != nil {
		return "", "", err
	}
	source = track.Language
	if source == "" {
		source = "auto"
	}
	var targets []string
	if err := logs.Model(&appdb.TranslationLog{}).Where("track_id = ? AND lines_translated > 0", trackID).
		Distinct().Pluck("target_lang", &targets).Error; err != nil {
		return "", "", err
	}
	if len(targets) == 1 {
		target = targets[0]
	}
	return source, target, nil
}

func listCorrections(main, logs *gorm.DB, out io.Writer) error {
	var lines []appdb.Line
	if err := correctionQuery(main).Order("updated_at desc").Find(&lines).Error; err != nil {
		return err
	}
	var approved []uint
	if err := logs.Model(&appdb.ApprovedCorrection{}).Pluck("line_id", &approved).Error; err != nil {
		return err
	}
	excluded, err := retrieval.EvaluationLines()
	if err != nil {
		return err
	}
	n := 0
	for _, l := range lines {
		if slices.Contains(approved, l.ID) || excluded[strings.TrimSpace(l.Original)] {
			continue
		}
		source, target, err := pairOf(main, logs, l.TrackID)
		if err != nil {
			return err
		}
		if target == "" {
			target = "unknown, use -target"
		}
		fmt.Fprintf(out, "%d  %s>%s\n  line: %q\n  AI:   %q\n  now:  %q\n", l.ID, source, target, l.Original, l.SuggestedTranslation, l.Translation)
		n++
	}
	fmt.Fprintf(out, "%d waiting. Anyone can edit a line, so read each one before approving it.\n", n)
	return nil
}

func approve(main, logs *gorm.DB, id uint, target string, out io.Writer) error {
	var line appdb.Line
	if err := correctionQuery(main).First(&line, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("is not a correction of an AI translation")
		}
		return err
	}
	excluded, err := retrieval.EvaluationLines()
	if err != nil {
		return err
	}
	if excluded[strings.TrimSpace(line.Original)] {
		return errors.New("is a line of an evaluation song, which is never used as an example")
	}
	source, guess, err := pairOf(main, logs, line.TrackID)
	if err != nil {
		return err
	}
	if target == "" {
		target = guess
	}
	if target == "" {
		return errors.New("the history does not say which language this is, add -target")
	}
	row := appdb.ApprovedCorrection{LineID: line.ID}
	if err := logs.Where(&row).Assign(map[string]any{
		"track_id": line.TrackID, "source_lang": source, "target_lang": target, "original": line.Original,
		"suggestion": line.SuggestedTranslation, "translation": line.Translation, "embed_model": "", "vector": nil,
	}).FirstOrCreate(&row).Error; err != nil {
		return err
	}
	fmt.Fprintf(out, "%d approved (%s>%s).\n", line.ID, source, target)
	return nil
}
