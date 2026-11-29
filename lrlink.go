package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Verbinding met de Lightroom-plugin, alleen binnen deze pc:
//
//	exe -> Lightroom: TCP localhost:58771 (de plugin luistert, wij versturen opdrachten)
//	Lightroom -> exe: de plugin schrijft link.txt in zijn eigen map; wij lezen die
//	                  10x per seconde. (De "send"-socket van Lightroom bleef bij
//	                  opnieuw verbinden hangen; een bestand kan dat niet.)
const lrToPort = 58771

type LRState struct {
	Module string `json:"module"` // library, develop, map, …
	Rating int    `json:"rating"` // -1 = geen foto
	Label  string `json:"label"`  // red, yellow, green, blue, purple, ""
	Pick   int    `json:"pick"`   // 1 pick, 0 geen, -1 reject
}

type LRLink struct {
	connected atomic.Bool
	quit      atomic.Bool

	mu      sync.Mutex
	out     net.Conn
	state   LRState
	version string
	valSeq  int
	seenVal bool
	linkMod time.Time

	lastDialLog time.Time
	linkPath    string // leeg = pluginTarget()/link.txt

	OnState func(LRState)
	OnValue func(param string, val float64)
	OnConn  func(bool)
}

func (l *LRLink) Connected() bool { return l.connected.Load() }

func (l *LRLink) State() (LRState, string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.state, l.version
}

func (l *LRLink) Send(format string, a ...any) bool {
	l.mu.Lock()
	c := l.out
	l.mu.Unlock()
	if c == nil {
		return false
	}
	c.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
	if _, err := fmt.Fprintf(c, format+"\n", a...); err != nil {
		l.dropOut(c, err)
		return false
	}
	return true
}

func (l *LRLink) dropOut(c net.Conn, err error) {
	l.mu.Lock()
	if l.out == c {
		l.out = nil
		logf("plugin: verbinding verbroken: %v", err)
	}
	l.mu.Unlock()
	c.Close()
}

// dialLR probeert IPv4 en IPv6 (localhost kan op Windows ::1 zijn).
func dialLR(port int) (net.Conn, error) {
	var last error
	for _, host := range []string{"127.0.0.1", "::1"} {
		c, err := net.DialTimeout("tcp", net.JoinHostPort(host, fmt.Sprint(port)), time.Second)
		if err == nil {
			return c, nil
		}
		last = err
	}
	return nil, last
}

func (l *LRLink) path() string {
	if l.linkPath != "" {
		return l.linkPath
	}
	return filepath.Join(pluginTarget(), "link.txt")
}

func (l *LRLink) Run() {
	lastPing := time.Time{}
	for !l.quit.Load() {
		// opdrachtkanaal open houden
		l.mu.Lock()
		hasOut := l.out != nil
		l.mu.Unlock()
		if !hasOut && time.Since(lastPing) > 2*time.Second {
			lastPing = time.Now()
			if c, err := dialLR(lrToPort); err == nil {
				l.mu.Lock()
				l.out = c
				l.mu.Unlock()
				logf("plugin: verbonden via %s", c.RemoteAddr())
				l.Send("SESSION")
				go l.drain(c)
			} else if time.Since(l.lastDialLog) > time.Minute {
				l.lastDialLog = time.Now()
				logf("plugin: geen verbinding met poort %d: %v", lrToPort, err)
			}
		} else if hasOut && time.Since(lastPing) > 3*time.Second {
			lastPing = time.Now()
			l.Send("PING") // houdt de verbinding levend en merkt een dichte verbinding op
		}

		l.pollLink()

		l.mu.Lock()
		fresh := !l.linkMod.IsZero() && time.Since(l.linkMod) < 6*time.Second
		up := l.out != nil && fresh
		l.mu.Unlock()
		if l.connected.Swap(up) != up {
			if !up {
				l.mu.Lock()
				l.state = LRState{Rating: -1}
				l.mu.Unlock()
			}
			if l.OnConn != nil {
				l.OnConn(up)
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	l.Stop()
}

// drain leest (en negeert) wat Lightroom eventueel terugstuurt, zodat een
// gesloten verbinding meteen opvalt.
func (l *LRLink) drain(c net.Conn) {
	buf := make([]byte, 256)
	for {
		if _, err := c.Read(buf); err != nil {
			l.dropOut(c, err)
			return
		}
	}
}

// pollLink leest link.txt als het bestand veranderd is.
func (l *LRLink) pollLink() {
	st, err := os.Stat(l.path())
	if err != nil {
		return
	}
	l.mu.Lock()
	same := st.ModTime().Equal(l.linkMod)
	l.mu.Unlock()
	if same {
		return
	}
	b, err := os.ReadFile(l.path())
	if err != nil || !strings.HasSuffix(strings.TrimRight(string(b), "\r\n"), "END") {
		return // half geschreven: volgende keer opnieuw
	}
	l.mu.Lock()
	l.linkMod = st.ModTime()
	l.mu.Unlock()
	sc := bufio.NewScanner(strings.NewReader(string(b)))
	for sc.Scan() {
		l.handle(strings.TrimSpace(sc.Text()))
	}
}

func (l *LRLink) handle(line string) {
	f := strings.Fields(line)
	if len(f) == 0 {
		return
	}
	switch f[0] {
	case "HB":
		if len(f) >= 3 {
			l.mu.Lock()
			if l.version != f[2] {
				l.version = f[2]
				logf("plugin: versie %s", f[2])
			}
			l.mu.Unlock()
		}
	case "STATE":
		// STATE <module> <sterren> <label> <pick>; module kan leeg zijn
		parts := strings.Split(line, " ")
		if len(parts) < 5 {
			return
		}
		mod := parts[1]
		r, _ := strconv.Atoi(parts[len(parts)-3])
		lbl := parts[len(parts)-2]
		p, _ := strconv.Atoi(parts[len(parts)-1])
		if lbl == "none" || lbl == "-" || lbl == "gray" || lbl == "grey" {
			lbl = ""
		}
		st := LRState{Module: mod, Rating: r, Label: lbl, Pick: p}
		l.mu.Lock()
		changed := st != l.state
		l.state = st
		l.mu.Unlock()
		if changed && l.OnState != nil {
			l.OnState(st)
		}
	case "VAL":
		// VAL <volgnummer> <regelaar> <waarde>
		if len(f) < 4 {
			return
		}
		seq, _ := strconv.Atoi(f[1])
		v, err := strconv.ParseFloat(f[3], 64)
		l.mu.Lock()
		isNew := seq != l.valSeq
		first := !l.seenVal // waarde van vóór de start niet tonen
		l.seenVal = true
		l.valSeq = seq
		l.mu.Unlock()
		if isNew && !first && err == nil && l.OnValue != nil {
			l.OnValue(f[2], v)
		}
	}
}

// Stop verbreekt de verbinding en stopt met opnieuw verbinden.
func (l *LRLink) Stop() {
	l.quit.Store(true)
	l.mu.Lock()
	if l.out != nil {
		l.out.Close()
		l.out = nil
	}
	l.mu.Unlock()
}

// moduleToPage: Lightroom-module → pagina.
func moduleToPage(m string) string {
	switch m {
	case "library":
		return "library"
	case "develop":
		return "develop"
	case "":
		return ""
	}
	return "other"
}
