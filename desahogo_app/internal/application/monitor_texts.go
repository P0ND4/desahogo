package application

// MonitorTexts are the fixed, localized texts of the menu bar item and alerts.
// Templates only take formatted sizes ({free}, {total}), never user input.
type MonitorTexts struct {
	FreeOf     string
	Open       string
	QuickClean string
	Scan       string
	Quit       string
	AlertTitle string
	AlertBody  string
	TestBody   string
	// AutoCleanTitle and AutoCleanBody announce an automatic cleanup; the body takes {freed}.
	AutoCleanTitle string
	AutoCleanBody  string
}

var monitorTranslations = map[string]MonitorTexts{
	"en": {
		FreeOf:         "Free: {free} of {total}",
		Open:           "Open Desahogo",
		QuickClean:     "Quick clean…",
		Scan:           "Scan now",
		Quit:           "Quit Desahogo",
		AlertTitle:     "Low disk space",
		AlertBody:      "Only {free} free on your Mac. Open Desahogo to free up space.",
		TestBody:       "This is a test alert. You have {free} free.",
		AutoCleanTitle: "Desahogo",
		AutoCleanBody:  "Desahogo freed {freed}",
	},
	"es": {
		FreeOf:         "Libre: {free} de {total}",
		Open:           "Abrir Desahogo",
		QuickClean:     "Limpieza rápida…",
		Scan:           "Analizar ahora",
		Quit:           "Salir de Desahogo",
		AlertTitle:     "Poco espacio en disco",
		AlertBody:      "Solo quedan {free} libres en tu Mac. Abre Desahogo para liberar espacio.",
		TestBody:       "Esta es una alerta de prueba. Tienes {free} libres.",
		AutoCleanTitle: "Desahogo",
		AutoCleanBody:  "Desahogo liberó {freed}",
	},
}

func monitorTexts(lang string) MonitorTexts {
	if t, ok := monitorTranslations[lang]; ok {
		return t
	}
	return monitorTranslations["en"]
}
