package desktop

import (
	"strings"
	"testing"
)

func TestMenuTextsFollowTheLanguage(t *testing.T) {
	es := menuTexts("es")
	if es.Window != "Ventana" || es.Minimize != "Minimizar" || es.FullScreen != "Pantalla completa" {
		t.Fatalf("spanish menu = %+v", es)
	}
	en := menuTexts("en")
	if en.Window != "Window" || en.Zoom != "Zoom" || en.FullScreen != "Toggle Full Screen" {
		t.Fatalf("english menu = %+v", en)
	}
	if de := menuTexts("de"); de.Window != "Fenster" || de.Minimize != "Im Dock ablegen" {
		t.Fatalf("german menu = %+v", de)
	}
	if ja := menuTexts("ja"); ja.Window != "ウインドウ" || ja.Minimize != "しまう" {
		t.Fatalf("japanese menu = %+v", ja)
	}
	if zh := menuTexts("zh-Hans"); zh.Window != "窗口" || zh.Minimize != "最小化" {
		t.Fatalf("chinese menu = %+v", zh)
	}
}

func TestMenuTextsCoverEverySupportedLanguage(t *testing.T) {
	langs := []string{"en", "es", "pt-BR", "fr", "de", "it", "nl", "ja", "zh-Hans", "ko", "ru", "tr"}
	if len(menuTranslations) != len(langs) {
		t.Fatalf("menu translations = %d languages, want %d", len(menuTranslations), len(langs))
	}
	for _, lang := range langs {
		txt, ok := menuTranslations[lang]
		if !ok {
			t.Fatalf("missing menu texts for %q", lang)
		}
		for _, label := range []string{txt.Window, txt.Minimize, txt.Zoom, txt.FullScreen} {
			if strings.TrimSpace(label) == "" {
				t.Errorf("%s: empty label in %+v", lang, txt)
			}
		}
	}
}

func TestMenuTextsFallBackToEnglish(t *testing.T) {
	for _, lang := range []string{"zh-Hant", "pt", "klingon"} {
		if got := menuTexts(lang); got != menuTexts("en") {
			t.Fatalf("unknown language %q must use English, got %+v", lang, got)
		}
	}
}

func TestBuildMenuHasAppEditAndWindowMenus(t *testing.T) {
	m := New(Deps{}).buildMenu("es")
	if len(m.Items) != 3 {
		t.Fatalf("menu has %d top-level items, want 3 (app, edit, window)", len(m.Items))
	}
	window := m.Items[2]
	if window.Label != "Ventana" || window.SubMenu == nil || len(window.SubMenu.Items) != 4 {
		t.Fatalf("window menu = %+v", window)
	}
	full := window.SubMenu.Items[3]
	if full.Label != "Pantalla completa" || full.Accelerator == nil || full.Accelerator.Key != "f" {
		t.Fatalf("full screen item = %+v", full)
	}
}
