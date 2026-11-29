package main

var trTable = map[string]map[string]string{
	"nl": {
		"tooltip": "Speed Editor → Lightroom", "status": "Status", "on": "Aan",
		"onTip": "Speed Editor gebruiken in Lightroom", "settings": "Instellingen en mapping…",
		"autostart": "Start met Windows", "quit": "Afsluiten",
		"running": "Speed Editor LR draait al (V1 of V2). Sluit die eerst af via het tray-icoon rechtsonder bij de klok.",
		"off":     "uit", "active": "actief", "paused": "gepauzeerd (Resolve draait)",
		"waiting": "wacht op Speed Editor", "authfail": "koppelen mislukt, opnieuw…", "lost": "verbinding verloren",
		"battery": "batterij", "chargingSuffix": " (laadt)",
		"page_global": "Algemeen", "page_library": "Bibliotheek", "page_develop": "Ontwikkelen", "page_other": "Overige modules", "battLow": "Batterij Speed Editor: %d%%", "wheel": "Wiel",
		"pageWord": "Pagina", "wheelOn": "Wiel aan", "wheelOff": "Wiel uit", "wheelOffShort": "wiel uit", "conn_usb": "USB", "conn_bluetooth": "Bluetooth", "devCount": "%d apparaten",
		"winTitle": "Speed Editor LR 2 — Instellingen", "noPlugin": "Lightroom-plugin niet verbonden — sneltoets gebruikt",
		"lrOn": "Lightroom-plugin verbonden", "lrOff": "Lightroom-plugin niet verbonden",
		"plugin": "Lightroom-plugin",
	},
	"en": {
		"tooltip": "Speed Editor → Lightroom", "status": "Status", "on": "On",
		"onTip": "Use the Speed Editor in Lightroom", "settings": "Settings and mapping…",
		"autostart": "Start with Windows", "quit": "Quit",
		"running": "Speed Editor LR is already running (V1 or V2). Quit it first via the tray icon next to the clock.",
		"off":     "off", "active": "active", "paused": "paused (Resolve is running)",
		"waiting": "waiting for Speed Editor", "authfail": "pairing failed, retrying…", "lost": "connection lost",
		"battery": "battery", "chargingSuffix": " (charging)",
		"page_global": "General", "page_library": "Library", "page_develop": "Develop", "page_other": "Other modules", "battLow": "Speed Editor battery: %d%%", "wheel": "Wheel",
		"pageWord": "Page", "wheelOn": "Wheel on", "wheelOff": "Wheel off", "wheelOffShort": "wheel off", "conn_usb": "USB", "conn_bluetooth": "Bluetooth", "devCount": "%d devices",
		"winTitle": "Speed Editor LR 2 — Settings", "noPlugin": "Lightroom plug-in not connected — using shortcut",
		"lrOn": "Lightroom plug-in connected", "lrOff": "Lightroom plug-in not connected",
		"plugin": "Lightroom plug-in",
	},
}

func tr(lang, key string) string {
	if v, ok := trTable[lang][key]; ok {
		return v
	}
	return trTable["nl"][key]
}
