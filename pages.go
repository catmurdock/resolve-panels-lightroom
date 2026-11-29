package main

import (
	"strings"
	"time"
)

// Lightroom Classic zet de module achteraan in de venstertitel:
// "<catalogus> - Adobe Photoshop Lightroom Classic - Develop".
var moduleWords = map[string]string{
	"library": "library", "bibliotheek": "library", "bibliothek": "library", "bibliothèque": "library",
	"develop": "develop", "ontwikkelen": "develop", "entwickeln": "develop", "développement": "develop",
	"map": "other", "kaart": "other", "karte": "other", "carte": "other",
	"book": "other", "boek": "other", "buch": "other", "livre": "other",
	"slideshow": "other", "diavoorstelling": "other", "diashow": "other", "diaporama": "other",
	"print": "other", "afdrukken": "other", "drucken": "other", "impression": "other",
	"web": "other",
}

func moduleFromTitle(title string) string {
	i := strings.LastIndex(title, " - ")
	if i < 0 {
		return ""
	}
	return moduleWords[strings.ToLower(strings.TrimSpace(title[i+3:]))]
}

// Valt de titel niet te lezen, dan leiden we de module af van wat we zelf sturen.
var moduleByCombo = map[string]string{
	"D": "develop", "CTRL+ALT+2": "develop",
	"G": "library", "E": "library", "C": "library", "N": "library", "CTRL+ALT+1": "library",
	"CTRL+ALT+3": "other", "CTRL+ALT+4": "other", "CTRL+ALT+5": "other",
	"CTRL+ALT+6": "other", "CTRL+ALT+7": "other",
}

func normCombo(s string) string {
	parts := strings.Split(s, "+")
	for i, p := range parts {
		parts[i] = strings.ToUpper(strings.TrimSpace(p))
	}
	return strings.Join(parts, "+")
}

// pageState houdt bij welke pagina actief is. Alleen de runner-goroutine
// schrijft; de UI leest via Page().
type pageState struct {
	detected   string // uit Lightroom
	manual     string // via knop gekozen; vervalt als de module wisselt
	titleWorks bool
	lastCheck  time.Time
}

func (r *Runner) Page() (active, detected, manual string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.activePageLocked(), r.ps.detected, r.ps.manual
}

func (r *Runner) activePageLocked() string {
	if r.ps.manual != "" {
		return r.ps.manual
	}
	if r.cfg.Get().AutoPage && r.ps.detected != "" {
		return r.ps.detected
	}
	return "global"
}

func (r *Runner) ActivePage() string {
	a, _, _ := r.Page()
	return a
}

func (r *Runner) setDetected(p string) {
	r.mu.Lock()
	changed := p != r.ps.detected
	if changed {
		r.ps.detected = p
		r.ps.manual = "" // andere module: automatisch volgen
	}
	r.mu.Unlock()
	if changed {
		r.notify()
	}
}

// detectModule leest de venstertitel als Lightroom vooraan staat.
func (r *Runner) detectModule(force bool) {
	// meerdere Speed Editors kunnen dit tegelijk aanroepen
	if force {
		r.detectMu.Lock()
	} else if !r.detectMu.TryLock() {
		return
	}
	defer r.detectMu.Unlock()
	if !force && time.Since(r.ps.lastCheck) < 250*time.Millisecond {
		return
	}
	r.ps.lastCheck = time.Now()
	// Plugin verbonden: Lightroom vertelt zelf welke module open is.
	if r.lr != nil && r.lr.Connected() {
		if st, _ := r.lr.State(); st.Module != "" {
			r.ps.titleWorks = true
			r.setDetected(moduleToPage(st.Module))
			return
		}
	}
	exe, title := foregroundInfo()
	f := strings.ToLower(strings.TrimSpace(r.cfg.Get().AppFilter))
	if f != "" && exe != f {
		return
	}
	if m := moduleFromTitle(title); m != "" {
		r.ps.titleWorks = true
		r.setDetected(m)
	}
}

func (r *Runner) inferFromCombo(action string) {
	if r.ps.titleWorks {
		return
	}
	if m, ok := moduleByCombo[normCombo(action)]; ok {
		r.setDetected(m)
	}
}

func (r *Runner) pageAction(a string) {
	a = strings.ToLower(strings.TrimSpace(a))
	r.mu.Lock()
	switch a {
	case "page:auto":
		r.ps.manual = ""
	case "page:next":
		order := []string{"global", "library", "develop", "other"}
		cur := r.activePageLocked()
		next := order[0]
		for i, p := range order {
			if p == cur {
				next = order[(i+1)%len(order)]
			}
		}
		r.ps.manual = next
	default:
		r.ps.manual = strings.TrimPrefix(a, "page:")
	}
	r.mu.Unlock()
	r.notify()
}
