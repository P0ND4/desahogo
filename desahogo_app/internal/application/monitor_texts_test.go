package application

import (
	"reflect"
	"strings"
	"testing"
)

// supportedLanguages mirrors SUPPORTED_LANGUAGES in the frontend.
var supportedLanguages = []string{"en", "es", "pt-BR", "fr", "de", "it", "nl", "ja", "zh-Hans", "ko", "ru", "tr"}

func TestMonitorTextsCoverEverySupportedLanguage(t *testing.T) {
	if len(monitorTranslations) != len(supportedLanguages) {
		t.Fatalf("monitor translations = %d languages, want %d", len(monitorTranslations), len(supportedLanguages))
	}
	for _, lang := range supportedLanguages {
		txt, ok := monitorTranslations[lang]
		if !ok {
			t.Fatalf("missing monitor texts for %q", lang)
		}
		v := reflect.ValueOf(txt)
		for i := 0; i < v.NumField(); i++ {
			if strings.TrimSpace(v.Field(i).String()) == "" {
				t.Errorf("%s: %s is empty", lang, v.Type().Field(i).Name)
			}
		}
		for _, want := range []struct{ text, placeholder string }{
			{txt.FreeOf, "{free}"}, {txt.FreeOf, "{total}"}, {txt.AlertBody, "{free}"},
			{txt.TestBody, "{free}"}, {txt.AutoCleanBody, "{freed}"},
		} {
			if !strings.Contains(want.text, want.placeholder) {
				t.Errorf("%s: %q lacks %s", lang, want.text, want.placeholder)
			}
		}
		for _, text := range []string{txt.Open, txt.Quit, txt.AlertBody} {
			if !strings.Contains(text, "Desahogo") {
				t.Errorf("%s: %q must name Desahogo", lang, text)
			}
		}
	}
}

func TestMonitorTextsUseNativeWording(t *testing.T) {
	cases := map[string]string{
		"pt-BR":   "Encerrar Desahogo",
		"fr":      "Quitter Desahogo",
		"de":      "Desahogo beenden",
		"ja":      "Desahogoを終了",
		"zh-Hans": "退出 Desahogo",
		"ru":      "Завершить Desahogo",
	}
	for lang, want := range cases {
		if got := monitorTexts(lang).Quit; got != want {
			t.Errorf("%s quit = %q, want %q", lang, got, want)
		}
	}
	if got := monitorTexts("de").FreeOf; got != "Frei: {free} von {total}" {
		t.Errorf("de free of = %q", got)
	}
}

func TestMonitorTextsFallBackToEnglish(t *testing.T) {
	for _, lang := range []string{"zh-Hant", "pt", "", "klingon"} {
		if monitorTexts(lang) != monitorTranslations["en"] {
			t.Errorf("%q must fall back to English", lang)
		}
	}
}
