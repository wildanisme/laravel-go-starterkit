package i18n_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"app/i18n"
	"app/resources"
)

func translator(t *testing.T) *i18n.Translator {
	t.Helper()

	translator, err := i18n.Load(resources.Lang)
	if err != nil {
		t.Fatal(err)
	}

	return translator
}

// frameworkMessages reads the validator's English templates from the
// installed framework's source, so an upgrade that adds or rewords one
// fails here rather than showing English in an Indonesian form.
func frameworkMessages(t *testing.T) []string {
	t.Helper()

	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "go.laravel.com").Output()
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(strings.TrimSpace(string(out)), "validation", "messages.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}

	var messages []string
	ast.Inspect(file, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok || spec.Names[0].Name != "messages" {
			return true
		}
		for _, elt := range spec.Values[0].(*ast.CompositeLit).Elts {
			value, _ := strconv.Unquote(elt.(*ast.KeyValueExpr).Value.(*ast.BasicLit).Value)
			messages = append(messages, value)
		}

		return false
	})
	if len(messages) == 0 {
		t.Fatal("found no validation messages in the framework")
	}

	return messages
}

func TestEveryFrameworkMessageHasAnIndonesianTemplate(t *testing.T) {
	translator := translator(t)

	for _, message := range frameworkMessages(t) {
		if translator.Text("id", i18n.Validation, message) == message {
			t.Errorf("no Indonesian translation for %q", message)
		}
	}
}

func TestTranslationsKeepTheirPlaceholders(t *testing.T) {
	translator := translator(t)
	placeholder := regexp.MustCompile(`:[A-Za-z]+`)

	for _, message := range frameworkMessages(t) {
		want := placeholder.FindAllString(strings.ToLower(message), -1)
		got := placeholder.FindAllString(strings.ToLower(translator.Text("id", i18n.Validation, message)), -1)
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(slices.Compact(want), slices.Compact(got)) {
			t.Errorf("%q: placeholders %v, translation has %v", message, want, got)
		}
	}
}

func TestRenderedMessagesAreTranslated(t *testing.T) {
	translator := translator(t)

	cases := map[string]string{
		"The email address field is required.":                                                "Kolom alamat email wajib diisi.",
		"The name field must not be greater than 255 characters.":                             "Kolom nama tidak boleh lebih dari 255 karakter.",
		"The code field must be 5 characters.":                                                "Kolom kode harus terdiri dari 5 karakter.",
		"The code field must be 5.":                                                           "Kolom kode harus bernilai 5.",
		"The email has already been taken.":                                                   "Email sudah digunakan.",
		"The password field confirmation does not match.":                                     "Konfirmasi kolom kata sandi tidak cocok.",
		"The password is incorrect.":                                                          "Kata sandi salah.",
		"The given password has appeared in a data leak. Please choose a different password.": "Kata sandi ini pernah muncul dalam kebocoran data. Silakan pilih kata sandi lain.",
	}
	for english, want := range cases {
		if got := translator.Validation("id", english); got != want {
			t.Errorf("%q\n got %q\nwant %q", english, got, want)
		}
	}
}

func TestUnknownTextAndLanguagesStayInEnglish(t *testing.T) {
	translator := translator(t)

	for _, locale := range []string{"en", "xx"} {
		if got := translator.Validation(locale, "The name field is required."); got != "The name field is required." {
			t.Errorf("%s: got %q", locale, got)
		}
	}
	if got := translator.Validation("id", "Paths start with a slash."); got != "Paths start with a slash." {
		t.Errorf("got %q", got)
	}
}

func TestPreferredReadsTheBaseLanguagesInOrder(t *testing.T) {
	got := i18n.Preferred("id-ID,id;q=0.9, en-US;q=0.8,*;q=0.1")
	if !slices.Equal(got, []string{"id", "en"}) {
		t.Fatalf("got %v", got)
	}
}

func TestEditedTranslationsWinOverTheShippedOnes(t *testing.T) {
	translator := translator(t)
	translator.Reload("v1", []i18n.Language{{Code: "id", Default: true}, {Code: "en"}}, []i18n.Override{
		{Locale: "id", Group: i18n.Validation, Source: "The :attribute field is required.", Value: ":Attribute harus diisi."},
		{Locale: "id", Group: i18n.Attributes, Source: "name", Value: "nama lengkap"},
	})

	if got := translator.Validation("id", "The name field is required."); got != "Nama lengkap harus diisi." {
		t.Fatalf("got %q", got)
	}
	if got := translator.Validation("id", "The email field must be a valid email address."); got != "Kolom email harus berupa alamat email yang valid." {
		t.Fatalf("shipped translations should still apply, got %q", got)
	}
}

func TestMissingTextFallsBackToTheDefaultLanguageButNeverForEnglish(t *testing.T) {
	translator := translator(t)
	translator.Reload("v1", []i18n.Language{{Code: "id", Default: true}, {Code: "en"}, {Code: "jv"}}, []i18n.Override{
		{Locale: "jv", Group: i18n.Attributes, Source: "name", Value: "jeneng"},
	})

	if got := translator.Validation("jv", "The name field is required."); got != "Kolom jeneng wajib diisi." {
		t.Fatalf("jv should borrow the Indonesian template, got %q", got)
	}
	if got := translator.Validation("en", "The name field is required."); got != "The name field is required." {
		t.Fatalf("English must stay English, got %q", got)
	}
	if translator.Default() != "id" {
		t.Fatalf("default is %q", translator.Default())
	}
}
