package main

import "strings"

type Preset struct {
	A  string `json:"a"` // actie
	NL string `json:"nl"`
	EN string `json:"en"`
}

type PresetGroup struct {
	NL    string   `json:"nl"`
	EN    string   `json:"en"`
	Items []Preset `json:"items"`
}

type WheelPreset struct {
	NL   string  `json:"nl"`
	EN   string  `json:"en"`
	Mode JogMode `json:"mode"`
}

// Namen van Lightroom-regelaars zoals Lightroom ze zelf noemt.
var lrParamNames = map[string][2]string{
	"Exposure": {"Belichting", "Exposure"}, "Contrast": {"Contrast", "Contrast"},
	"Highlights": {"Hooglichten", "Highlights"}, "Shadows": {"Schaduwen", "Shadows"},
	"Whites": {"Witte tinten", "Whites"}, "Blacks": {"Zwarte tinten", "Blacks"},
	"Temperature": {"Temperatuur", "Temperature"}, "Tint": {"Kleurtint", "Tint"},
	"Texture": {"Structuur", "Texture"}, "Clarity": {"Helderheid", "Clarity"},
	"Dehaze": {"Nevel verwijderen", "Dehaze"}, "Vibrance": {"Levendigheid", "Vibrance"},
	"Saturation": {"Verzadiging", "Saturation"},
}

func paramName(p, lang string) string {
	for k, v := range lrParamNames {
		if strings.EqualFold(k, p) {
			if lang == "en" {
				return v[1]
			}
			return v[0]
		}
	}
	return p
}

var presetGroups = func() []PresetGroup {
	g := []PresetGroup{
		{"Pagina en wiel", "Page and wheel", []Preset{
			{"page:next", "Volgende pagina", "Next page"},
			{"wheel:toggle", "Wiel aan/uit", "Wheel on/off"},
			{"page:auto", "Pagina automatisch (volg Lightroom)", "Page automatic (follow Lightroom)"},
			{"page:global", "Pagina Algemeen", "Page General"},
			{"page:library", "Pagina Bibliotheek", "Page Library"},
			{"page:develop", "Pagina Ontwikkelen", "Page Develop"},
			{"page:other", "Pagina Overige modules", "Page Other modules"},
		}},
		{"Beoordelen", "Rating", []Preset{
			{"Shift+1", "★ 1 + volgende", "★ 1 + next"}, {"Shift+2", "★ 2 + volgende", "★ 2 + next"},
			{"Shift+3", "★ 3 + volgende", "★ 3 + next"}, {"Shift+4", "★ 4 + volgende", "★ 4 + next"},
			{"Shift+5", "★ 5 + volgende", "★ 5 + next"}, {"0", "★ wissen", "★ clear"},
			{"Shift+0", "★ wissen + volgende", "★ clear + next"},
			{"1", "★ 1", "★ 1"}, {"2", "★ 2", "★ 2"}, {"3", "★ 3", "★ 3"}, {"4", "★ 4", "★ 4"}, {"5", "★ 5", "★ 5"},
			{"]", "★ omhoog", "★ up"}, {"[", "★ omlaag", "★ down"},
			{"P", "Pick", "Pick"}, {"Shift+P", "Pick + volgende", "Pick + next"},
			{"X", "Reject", "Reject"}, {"Shift+X", "Reject + volgende", "Reject + next"}, {"U", "Unflag", "Unflag"},
			{"6", "Label rood", "Label red"}, {"7", "Label geel", "Label yellow"},
			{"8", "Label groen", "Label green"}, {"9", "Label blauw", "Label blue"},
			{"Shift+6", "Label rood + volgende", "Label red + next"}, {"Shift+7", "Label geel + volgende", "Label yellow + next"},
			{"Shift+8", "Label groen + volgende", "Label green + next"}, {"Shift+9", "Label blauw + volgende", "Label blue + next"},
			{"B", "Snelle verzameling", "Quick collection"}, {"CapsLock", "Automatisch doorgaan aan/uit", "Auto advance on/off"},
		}},
		{"Navigatie", "Navigation", []Preset{
			{"Right", "Volgende foto", "Next photo"}, {"Left", "Vorige foto", "Previous photo"},
			{"Home", "Eerste foto", "First photo"}, {"End", "Laatste foto", "Last photo"},
			{"Up", "Omhoog (raster)", "Up (grid)"}, {"Down", "Omlaag (raster)", "Down (grid)"},
		}},
		{"Weergave", "View", []Preset{
			{"G", "Raster", "Grid"}, {"E", "Loep", "Loupe"}, {"C", "Vergelijken", "Compare"},
			{"N", "Overzicht (survey)", "Survey"}, {"F", "Volledig scherm", "Full screen"},
			{"L", "Lichten uit", "Lights out"}, {"Z", "Zoom 1:1", "Zoom 1:1"},
			{"Ctrl+=", "Inzoomen", "Zoom in"}, {"Ctrl+-", "Uitzoomen", "Zoom out"},
			{"Tab", "Zijpanelen verbergen", "Hide side panels"}, {"Shift+Tab", "Alle panelen verbergen", "Hide all panels"},
			{"I", "Info-overlay", "Info overlay"}, {"F11", "Tweede scherm", "Second window"},
			{"Ctrl+Enter", "Diavoorstelling", "Slideshow"},
		}},
		{"Modules", "Modules", []Preset{
			{"Ctrl+Alt+1", "Bibliotheek", "Library"}, {"D", "Ontwikkelen", "Develop"},
			{"Ctrl+Alt+3", "Kaart", "Map"}, {"Ctrl+Alt+7", "Afdrukken", "Print"},
		}},
		{"Ontwikkelen", "Develop", []Preset{
			{"\\", "Voor / na", "Before / after"}, {"R", "Uitsnijden", "Crop"},
			{"Q", "Vlekken verwijderen", "Spot removal"}, {"V", "Zwart-wit", "Black & white"},
			{"W", "Witbalans-pipet", "White balance picker"}, {"Ctrl+U", "Automatische toon", "Auto tone"},
			{"Ctrl+Shift+R", "Instellingen resetten", "Reset settings"},
			{"Ctrl+Shift+C", "Instellingen kopiëren", "Copy settings"}, {"Ctrl+Shift+V", "Instellingen plakken", "Paste settings"},
			{"Ctrl+Alt+V", "Vorige plakken", "Paste from previous"}, {"Ctrl+Shift+S", "Synchroniseren", "Sync settings"},
			{"Ctrl+'", "Virtuele kopie", "Virtual copy"},
			{"Ctrl+[", "Linksom draaien", "Rotate left"}, {"Ctrl+]", "Rechtsom draaien", "Rotate right"},
		}},
		{"Bestand", "File", []Preset{
			{"Ctrl+Shift+E", "Exporteren…", "Export…"}, {"Ctrl+Alt+Shift+E", "Exporteren met vorige", "Export with previous"},
			{"Ctrl+Shift+I", "Importeren…", "Import…"}, {"Ctrl+E", "Bewerken in Photoshop", "Edit in Photoshop"},
			{"Ctrl+Z", "Ongedaan maken", "Undo"}, {"Ctrl+Y", "Opnieuw", "Redo"}, {"Delete", "Verwijderen", "Delete"},
		}},
	}
	// Lightroom-plugin
	lr := PresetGroup{NL: "Lightroom-plugin", EN: "Lightroom plug-in"}
	lr.Items = append(lr.Items,
		Preset{"lr:cmd:autotone", "Automatische toon (plugin)", "Auto tone (plug-in)"},
		Preset{"lr:cmd:autowb", "Automatische witbalans (plugin)", "Auto white balance (plug-in)"},
		Preset{"lr:cmd:resetall", "Alles resetten (plugin)", "Reset all (plug-in)"},
		Preset{"lr:module:library", "Naar Bibliotheek (plugin)", "To Library (plug-in)"},
		Preset{"lr:module:develop", "Naar Ontwikkelen (plugin)", "To Develop (plug-in)"},
	)
	for _, p := range lrParams {
		n := lrParamNames[p]
		lr.Items = append(lr.Items,
			Preset{"lr:inc:" + p, n[0] + " +", n[1] + " +"},
			Preset{"lr:dec:" + p, n[0] + " −", n[1] + " −"},
			Preset{"lr:reset:" + p, n[0] + " resetten", "Reset " + n[1]},
		)
	}
	return append(g, lr)
}()

var wheelPresets = func() []WheelPreset {
	w := []WheelPreset{
		{"Foto's bladeren", "Browse photos", JogMode{Label: "Foto's bladeren", Left: "Left", Right: "Right", Step: perTurn(24), IntervalMs: 120}},
		{"Snel bladeren", "Browse fast", JogMode{Label: "Snel bladeren", Left: "Left", Right: "Right", Step: perTurn(48), IntervalMs: 60}},
		{"Zoom", "Zoom", JogMode{Label: "Zoom", Left: "Ctrl+-", Right: "Ctrl+=", Step: perTurn(8), IntervalMs: 150}},
		{"Regelaar kiezen", "Select slider", JogMode{Label: "Regelaar kiezen", Left: ",", Right: ".", Step: perTurn(12), IntervalMs: 150}},
		{"Geselecteerde regelaar (zonder plugin)", "Selected slider (no plug-in)", JogMode{Label: "Geselecteerde regelaar", Left: "-", Right: "=", Step: perTurn(40), IntervalMs: 40}},
		{"Sterren omhoog/omlaag", "Rating up/down", JogMode{Label: "Sterren", Left: "[", Right: "]", Step: perTurn(6), IntervalMs: 200}},
	}
	for _, p := range lrParams {
		n := lrParamNames[p]
		m := lrJog(n[0], p, perTurn(40), 30)
		if p == "Exposure" { // nauwkeurig: vaste stappen van 0,05
			m = lrJogFixed(n[0], p, "0.05", perTurn(40), 30)
		}
		w = append(w, WheelPreset{n[0] + " (plugin)", n[1] + " (plug-in)", m})
	}
	return w
}()

// actionName: leesbare naam voor de melding op het scherm.
func actionName(a, lang string) string {
	steps := splitMacro(a)
	if len(steps) > 1 {
		var names []string
		for _, s := range steps {
			names = append(names, actionName(s, lang))
		}
		return strings.Join(names, " → ")
	}
	if p := strings.SplitN(a, ":", 4); len(p) == 4 && strings.EqualFold(p[0], "lr") {
		per := p[3]
		if lang != "en" {
			per = strings.Replace(per, ".", ",", 1)
		}
		return actionName(strings.Join(p[:3], ":"), lang) + " (" + per + ")"
	}
	n := normCombo(a)
	for _, g := range presetGroups {
		for _, p := range g.Items {
			if normCombo(p.A) == n {
				if lang == "en" {
					return p.EN
				}
				return p.NL
			}
		}
	}
	return a
}

// Standaardnamen van wielfuncties meevertalen bij taalwissel.
func translateJogLabel(label, lang string) string {
	pairs := [][2]string{{"Foto's bladeren", "Browse photos"}, {"Snel bladeren", "Browse fast"},
		{"Regelaar kiezen", "Select slider"}, {"Geselecteerde regelaar", "Selected slider"}, {"Sterren", "Rating"}}
	for _, v := range lrParamNames {
		pairs = append(pairs, [2]string{v[0], v[1]})
	}
	for _, p := range pairs {
		if lang == "en" && label == p[0] {
			return p[1]
		}
		if lang != "en" && label == p[1] {
			return p[0]
		}
	}
	return label
}
