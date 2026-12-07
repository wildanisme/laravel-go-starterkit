package i18n_test

import (
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"app/i18n"
)

// literal matches t('...') with the single quotes the formatter writes.
var literal = regexp.MustCompile(`\bt\(\s*'((?:[^'\\]|\\.)*)'`)

func frontendTexts(t *testing.T) []string {
	t.Helper()

	var texts []string
	root := os.DirFS("../resources/js")
	err := fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !(strings.HasSuffix(path, ".vue") || strings.HasSuffix(path, ".ts")) {
			return err
		}
		data, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		for _, match := range literal.FindAllStringSubmatch(string(data), -1) {
			texts = append(texts, strings.ReplaceAll(match[1], `\'`, `'`))
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(texts)

	return slices.Compact(texts)
}

func TestEveryFrontendTextHasAnIndonesianTranslation(t *testing.T) {
	ui := translator(t).Shipped("id")[i18n.UI]

	for _, text := range frontendTexts(t) {
		if ui[text] == "" {
			t.Errorf("no Indonesian translation for %q", text)
		}
	}
}

func TestTheDictionaryKeepsNoUnusedFrontendText(t *testing.T) {
	used := frontendTexts(t)

	for text := range translator(t).Shipped("id")[i18n.UI] {
		if !slices.Contains(used, text) {
			t.Errorf("%q is translated but no longer used", text)
		}
	}
}
