package language

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
)

func mustFind(t *testing.T, code string) Language {
	t.Helper()
	language, err := Find(code)
	if err != nil {
		t.Fatal(err)
	}
	return language
}

func TestEveryLanguageIsComplete(t *testing.T) {
	for _, code := range Codes() {
		t.Run(code, func(t *testing.T) {
			language := mustFind(t, code)
			if len(language.Weekdays) != 7 || len(language.Months) != 12 {
				t.Errorf("got %d weekdays and %d months", len(language.Weekdays), len(language.Months))
			}
			assertFilled(t, reflect.ValueOf(language))
			details, err := toml.DecodeFS(files, "files/"+code+".toml", &Language{})
			if err != nil || len(details.Undecoded()) > 0 {
				t.Errorf("unknown texts %v, %v", details.Undecoded(), err)
			}
			for _, text := range []string{language.Edition.ManyStories, language.Edition.ManyMinutes, language.Edition.StoryMinutes} {
				if !strings.Contains(text, "{number}") {
					t.Errorf("%q has no {number}", text)
				}
			}
			for _, date := range []string{language.FormatLongDate(time.Now()), language.FormatShortDate(time.Now())} {
				if strings.ContainsAny(date, "{}") {
					t.Errorf("unfinished date %q", date)
				}
			}
		})
	}
}

func assertFilled(t *testing.T, value reflect.Value) {
	t.Helper()
	for i := range value.NumField() {
		name, field := value.Type().Field(i).Name, value.Field(i)
		if field.Kind() == reflect.Struct {
			assertFilled(t, field)
		} else if field.IsZero() {
			t.Errorf("%s is missing", name)
		}
	}
}

func TestDatesFollowTheLanguage(t *testing.T) {
	day := time.Date(2026, 3, 7, 0, 0, 0, 0, time.UTC)
	for code, want := range map[string][2]string{
		"en":    {"Saturday, March 7, 2026", "March 7"},
		"es":    {"Sábado, 7 de marzo de 2026", "7 de marzo"},
		"pt-BR": {"Sábado, 7 de março de 2026", "7 de março"},
	} {
		language := mustFind(t, code)
		if got := [2]string{language.FormatLongDate(day), language.FormatShortDate(day)}; got != want {
			t.Errorf("%s: got %q, want %q", code, got, want)
		}
	}
}

func TestEnglishDatesMatchGo(t *testing.T) {
	english := mustFind(t, Default)
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for range 365 {
		if got, want := english.FormatLongDate(day), day.Format("Monday, January 2, 2006"); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
		day = day.AddDate(0, 0, 1)
	}
}

func TestNumbersChooseTheRightWord(t *testing.T) {
	edition := mustFind(t, "pt-BR").Edition
	for got, want := range map[string]string{
		edition.CountStories(1):      "1 notícia",
		edition.CountStories(3):      "3 notícias",
		edition.CountMinutes(1):      "1 minuto de leitura",
		edition.CountMinutes(8):      "8 minutos de leitura",
		edition.CountStoryMinutes(2): "2 min de leitura",
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestUnknownLanguageListsTheChoices(t *testing.T) {
	for _, code := range []string{"", "xx", "../en", "pt-br"} {
		if _, err := Find(code); err == nil || !strings.Contains(err.Error(), "en, es, pt-BR") {
			t.Errorf("%q: got %v", code, err)
		}
	}
}
