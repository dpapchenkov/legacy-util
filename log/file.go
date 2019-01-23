package log

import (
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"
)

// file driver type
type DrvFile struct {
	m  *sync.Mutex
	sp Priority
	p  string
	f  *os.File
}

// Configures file log output. Uses os.Stderr if path is "", stdPriority
// is used for redirected standard logger.
// Output format is syslog-like, but shows priority instead of tag and pid.
// Output columns delimited by \t, so you can easily parse output with cut
// and other such tools.
func ConfigureFile(path string, stdPriority Priority) (Driver, error) {
	if Configured() {
		return nil, fmt.Errorf("logging already configured")
	}
	d := &DrvFile{m: &sync.Mutex{}, sp: stdPriority, p: path, f: nil}
	if path != "" {
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, err
		}
		d.f = f
	} else {
		d.f = os.Stderr
	}
	log.SetFlags(log.Lshortfile)
	log.SetOutput(d)
	config.driver = d
	return d, nil
}

// Used only for redirected standard logger, do not use directly
func (d *DrvFile) Write(p []byte) (n int, err error) {
	if d.sp > config.level {
		return 0, nil
	}
	now := time.Now().Local().Format("Jan 02 15:04:05")
	file, line, message, _ := extractStdPrefix(string(p))
	message = fmt.Sprintf("%s\t%s\t%s:%s\t%s", now, d.sp, file, line, message)
	d.m.Lock()
	defer d.m.Unlock()
	return d.f.WriteString(message)
}

func (d *DrvFile) send(priority Priority, depth int, message string) error {
	now := time.Now().Local().Format("Jan 02 15:04:05")
	file, line, fun, ok := Trace(depth + 1)
	if ok {
		message = fmt.Sprintf("%s\t%s\t%s:%d %s()\t%s", now, priority, file,
			line, fun, message)
	} else {
		message = fmt.Sprintf("%s\t%s\t\t%s", now, priority, file, line, fun,
			message)
	}
	if !strings.HasSuffix(message, "\n") {
		message += "\n"
	}
	d.m.Lock()
	defer d.m.Unlock()
	_, e := d.f.WriteString(message)
	return e
}

// Reopens log file if it is a file, switches logging to stderr if
// operation fails
func (d *DrvFile) Rotate() error {
	if d.p == "" {
		return nil
	}
	d.m.Lock()
	defer d.m.Unlock()
	e := d.f.Close()
	if e != nil {
		d.p = ""
		d.f = os.Stderr
		return e
	}
	f, e := os.OpenFile(d.p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if e != nil {
		d.p = ""
		d.f = os.Stderr
		return e
	}
	d.f = f
	return nil
}

// Closes output file and switches output to stderr, does nothing if it's
// already stderr
func (d *DrvFile) Close() error {
	if d.p == "" {
		return nil
	}
	d.m.Lock()
	defer d.m.Unlock()
	e := d.f.Close()
	d.f = os.Stderr
	d.p = ""
	return e
}
