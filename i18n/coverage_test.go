package i18n_test

import (
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"app/i18n"
)

var (
	// frontendText matches t('...') with the single quotes the formatter writes.
	frontendText = regexp.MustCompile(`\bt\(\s*'((?:[^'\\]|\\.)*)'`)
	// serverText matches i18n.T(ctx, "...") and a rule's own .Message("...").
	serverText = regexp.MustCompile(`(?:\bi18n\.T\(\s*\w+,\s*|\.\s*Message\()("(?:[^"\\]|\\.)*")`)
	// fieldLabel matches a validated field's .Label("...").
	fieldLabel = regexp.MustCompile(`\.Label\(("(?:[^"\\]|\\.)*")\)`)
)

// collect gathers the texts pattern finds in the files under dirs whose
// names end in one of suffixes, unquoting each with unquote.
func collect(t *testing.T, pattern *regexp.Regexp, unquote func(string) (string, error), suffixes []string, dirs ...string) []string {
	t.Helper()

	var texts []string
	for _, dir := range dirs {
		root := os.DirFS(dir)
		err := fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || strings.HasSuffix(path, "_test.go") ||
				!slices.ContainsFunc(suffixes, func(s string) bool { return strings.HasSuffix(path, s) }) {
				return err
			}
			data, err := fs.ReadFile(root, path)
			if err != nil {
				return err
			}
			for _, match := range pattern.FindAllStringSubmatch(string(data), -1) {
				text, err := unquote(match[1])
				if err != nil {
					t.Errorf("%s/%s: %v", dir, path, err)
				}
				texts = append(texts, text)
			}

			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	slices.Sort(texts)

	return slices.Compact(texts)
}

func frontendTexts(t *testing.T) []string {
	return collect(t, frontendText, func(s string) (string, error) { return strings.ReplaceAll(s, `\'`, `'`), nil },
		[]string{".vue", ".ts"}, "../resources/js")
}

var serverDirs = []string{"../handlers", "../models", "../middleware", "../actions", "../bootstrap", "../mails", "../jobs", "../listeners"}

func serverTexts(t *testing.T) []string {
	return collect(t, serverText, strconv.Unquote, []string{".go"}, existing(serverDirs)...)
}

func existing(dirs []string) []string {
	return slices.DeleteFunc(slices.Clone(dirs), func(dir string) bool {
		_, err := os.Stat(dir)
		return err != nil
	})
}

func TestEveryTextHasAnIndonesianTranslation(t *testing.T) {
	shipped := translator(t).Shipped("id")

	for group, texts := range map[string][]string{
		i18n.UI:         frontendTexts(t),
		i18n.Messages:   serverTexts(t),
		i18n.Attributes: collect(t, fieldLabel, strconv.Unquote, []string{".go"}, existing(serverDirs)...),
	} {
		for _, text := range texts {
			if shipped[group][text] == "" {
				t.Errorf("no Indonesian translation for %q in %s", text, group)
			}
		}
	}
}

func TestTheDictionaryKeepsNoUnusedText(t *testing.T) {
	shipped := translator(t).Shipped("id")

	for group, used := range map[string][]string{i18n.UI: frontendTexts(t), i18n.Messages: serverTexts(t)} {
		for text := range shipped[group] {
			if !slices.Contains(used, text) {
				t.Errorf("%q is translated in %s but no longer used", text, group)
			}
		}
	}
}
