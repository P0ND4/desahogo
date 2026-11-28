package desktop

import "testing"

func TestMenuTextsFollowTheLanguage(t *testing.T) {
	es := menuTexts("es")
	if es.Window != "Ventana" || es.Minimize != "Minimizar" || es.FullScreen != "Pantalla completa" {
		t.Fatalf("spanish menu = %+v", es)
	}
	en := menuTexts("en")
	if en.Window != "Window" || en.Zoom != "Zoom" || en.FullScreen != "Toggle Full Screen" {
		t.Fatalf("english menu = %+v", en)
	}
}

func TestMenuTextsFallBackToEnglish(t *testing.T) {
	if got := menuTexts("ja"); got != menuTexts("en") {
		t.Fatalf("unknown language must use English, got %+v", got)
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
