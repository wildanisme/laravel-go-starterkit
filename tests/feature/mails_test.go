package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
)

func TestResetLinksAreWrittenInTheRecipientsLanguage(t *testing.T) {
	client := withLanguages(t)
	emails := mailtest.New(client)
	english := client.Create(factories.User)
	unset := client.Create(factories.User)
	if err := model.Update(client.Context(), &english, db.Values{"locale": "en"}); err != nil {
		t.Fatal(err)
	}

	// The request is in Indonesian, but the owner of the account chose English.
	client.Post("/administrator/forgot-password", url.Values{"email": {english.Email}})
	client.WithCookie("locale", "en").Post("/administrator/forgot-password", url.Values{"email": {unset.Email}})

	sent := emails.Queued[mails.ResetPassword]()
	if len(sent) != 2 {
		t.Fatalf("queued %d reset emails, want 2", len(sent))
	}
	if got := sent[0].Mailable.Subject; got != "Reset your password" {
		t.Errorf("English recipient got subject %q", got)
	}
	if got := sent[1].Mailable.Subject; got != "Atur ulang kata sandi Anda" {
		t.Errorf("recipient without a choice got subject %q, want the default language", got)
	}
}

func TestTheResetEmailRendersInItsLanguage(t *testing.T) {
	client := withLanguages(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	message, err := mails.NewResetPassword(client.Context(), &user, "https://example.com/reset/abc")
	if err != nil {
		t.Fatal(err)
	}
	if err := mail.To(&user).Send(client.Context(), message); err != nil {
		t.Fatal(err)
	}

	html := emails.Sent[mails.ResetPassword]()[0].HTML
	for _, want := range []string{`<html lang="id">`, "Atur ulang kata sandi", "https://example.com/reset/abc", "Hak cipta dilindungi"} {
		if !strings.Contains(html, want) {
			t.Errorf("email lacks %q", want)
		}
	}
}
