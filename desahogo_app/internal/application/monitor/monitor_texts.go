package monitor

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
	"pt-BR": {
		FreeOf:         "Livre: {free} de {total}",
		Open:           "Abrir Desahogo",
		QuickClean:     "Limpeza rápida…",
		Scan:           "Analisar agora",
		Quit:           "Encerrar Desahogo",
		AlertTitle:     "Pouco espaço em disco",
		AlertBody:      "Apenas {free} livres no seu Mac. Abra o Desahogo para liberar espaço.",
		TestBody:       "Este é um alerta de teste. Você tem {free} livres.",
		AutoCleanTitle: "Desahogo",
		AutoCleanBody:  "O Desahogo liberou {freed}",
	},
	"fr": {
		FreeOf:         "Libre : {free} sur {total}",
		Open:           "Ouvrir Desahogo",
		QuickClean:     "Nettoyage rapide…",
		Scan:           "Analyser maintenant",
		Quit:           "Quitter Desahogo",
		AlertTitle:     "Espace disque faible",
		AlertBody:      "Plus que {free} libres sur votre Mac. Ouvrez Desahogo pour libérer de l’espace.",
		TestBody:       "Ceci est une alerte de test. Espace disponible : {free}.",
		AutoCleanTitle: "Desahogo",
		AutoCleanBody:  "Desahogo a libéré {freed}",
	},
	"de": {
		FreeOf:         "Frei: {free} von {total}",
		Open:           "Desahogo öffnen",
		QuickClean:     "Schnell bereinigen…",
		Scan:           "Jetzt analysieren",
		Quit:           "Desahogo beenden",
		AlertTitle:     "Wenig Speicherplatz",
		AlertBody:      "Nur noch {free} frei auf Ihrem Mac. Öffnen Sie Desahogo, um Speicher freizugeben.",
		TestBody:       "Dies ist eine Testmitteilung. Frei: {free}.",
		AutoCleanTitle: "Desahogo",
		AutoCleanBody:  "Desahogo hat {freed} freigegeben",
	},
	"it": {
		FreeOf:         "Libero: {free} su {total}",
		Open:           "Apri Desahogo",
		QuickClean:     "Pulizia rapida…",
		Scan:           "Analizza ora",
		Quit:           "Esci da Desahogo",
		AlertTitle:     "Spazio su disco insufficiente",
		AlertBody:      "Solo {free} liberi sul Mac. Apri Desahogo per liberare spazio.",
		TestBody:       "Questo è un avviso di prova. Spazio libero: {free}.",
		AutoCleanTitle: "Desahogo",
		AutoCleanBody:  "Desahogo ha liberato {freed}",
	},
	"nl": {
		FreeOf:         "Vrij: {free} van {total}",
		Open:           "Open Desahogo",
		QuickClean:     "Snel opschonen…",
		Scan:           "Nu analyseren",
		Quit:           "Stop Desahogo",
		AlertTitle:     "Weinig schijfruimte",
		AlertBody:      "Nog maar {free} vrij op je Mac. Open Desahogo om ruimte vrij te maken.",
		TestBody:       "Dit is een testmelding. Vrij: {free}.",
		AutoCleanTitle: "Desahogo",
		AutoCleanBody:  "Desahogo heeft {freed} vrijgemaakt",
	},
	"ja": {
		FreeOf:         "空き: {free}／{total}",
		Open:           "Desahogoを開く",
		QuickClean:     "クイッククリーン…",
		Scan:           "今すぐスキャン",
		Quit:           "Desahogoを終了",
		AlertTitle:     "ディスクの空き容量が不足しています",
		AlertBody:      "Macの空き容量は残り{free}です。Desahogoを開いて空き容量を増やしましょう。",
		TestBody:       "これはテスト通知です。空き容量: {free}",
		AutoCleanTitle: "Desahogo",
		AutoCleanBody:  "Desahogoが{freed}を解放しました",
	},
	"zh-Hans": {
		FreeOf:         "可用：{free}，共 {total}",
		Open:           "打开 Desahogo",
		QuickClean:     "快速清理…",
		Scan:           "立即扫描",
		Quit:           "退出 Desahogo",
		AlertTitle:     "磁盘空间不足",
		AlertBody:      "你的 Mac 仅剩 {free} 可用空间。打开 Desahogo 释放空间。",
		TestBody:       "这是一条测试提醒。可用空间：{free}。",
		AutoCleanTitle: "Desahogo",
		AutoCleanBody:  "Desahogo 已释放 {freed}",
	},
	"ko": {
		FreeOf:         "사용 가능: {free} / {total}",
		Open:           "Desahogo 열기",
		QuickClean:     "빠른 정리…",
		Scan:           "지금 검사",
		Quit:           "Desahogo 종료",
		AlertTitle:     "디스크 공간 부족",
		AlertBody:      "Mac의 여유 공간이 {free}밖에 남지 않았습니다. Desahogo를 열어 공간을 확보하세요.",
		TestBody:       "테스트 알림입니다. 사용 가능한 공간: {free}",
		AutoCleanTitle: "Desahogo",
		AutoCleanBody:  "Desahogo가 {freed}를 확보했습니다",
	},
	"ru": {
		FreeOf:         "Свободно: {free} из {total}",
		Open:           "Открыть Desahogo",
		QuickClean:     "Быстрая очистка…",
		Scan:           "Сканировать",
		Quit:           "Завершить Desahogo",
		AlertTitle:     "Мало места на диске",
		AlertBody:      "На вашем Mac свободно всего {free}. Откройте Desahogo, чтобы освободить место.",
		TestBody:       "Это тестовое уведомление. Свободно: {free}.",
		AutoCleanTitle: "Desahogo",
		AutoCleanBody:  "Desahogo освободил {freed}",
	},
	"tr": {
		FreeOf:         "Boş: {free} / {total}",
		Open:           "Desahogo'yu Aç",
		QuickClean:     "Hızlı temizlik…",
		Scan:           "Şimdi tara",
		Quit:           "Desahogo'dan Çık",
		AlertTitle:     "Disk alanı az",
		AlertBody:      "Mac'inizde yalnızca {free} boş alan kaldı. Yer açmak için Desahogo'yu açın.",
		TestBody:       "Bu bir test uyarısıdır. Boş alan: {free}.",
		AutoCleanTitle: "Desahogo",
		AutoCleanBody:  "Desahogo yer açtı: {freed}",
	},
}

// Texts returns the texts for lang, falling back to English.
func Texts(lang string) MonitorTexts {
	if t, ok := monitorTranslations[lang]; ok {
		return t
	}
	return monitorTranslations["en"]
}
