package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Klein logbestand voor diagnose: %APPDATA%\SpeedEditorLR2\log.txt
var (
	logMu sync.Mutex
	logF  *os.File
)

func openLog() {
	p := filepath.Join(configDir(), "log.txt")
	os.MkdirAll(filepath.Dir(p), 0o755)
	if st, err := os.Stat(p); err == nil && st.Size() > 512*1024 {
		os.Rename(p, p+".old")
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err == nil {
		logMu.Lock()
		logF = f
		logMu.Unlock()
	}
}

func logf(format string, a ...any) {
	logMu.Lock()
	defer logMu.Unlock()
	if logF == nil {
		return
	}
	fmt.Fprintf(logF, "%s  %s\n", time.Now().Format("2006-01-02 15:04:05.000"), fmt.Sprintf(format, a...))
}
