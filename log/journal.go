// SystemD journal support based on CoreOS Implementation
// Copyright © 2015 CoreOS, Inc.
// Copyright © 2019 Dmitry V. Papchenkoff
// License: Apache 2.0 http://www.apache.org/licenses/LICENSE-2.0
// Other drivers written from scratch and MIT-licensed.
package log

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

// type for journal driver
type DrvJournal struct {
	m  *sync.Mutex
	c  net.Conn
	sp Priority
}

// Configures output to systemd journal, stdPriority used for standard logger
func ConfigureJournal(stdPriority Priority) (Driver, error) {
	if Configured() {
		return nil, fmt.Errorf("logging already configured")
	}
	c, e := net.Dial("unixgram", "/run/systemd/journal/socket")
	if e != nil {
		return nil, e
	}
	d := &DrvJournal{&sync.Mutex{}, c, stdPriority}
	log.SetFlags(log.Lshortfile)
	log.SetOutput(d)
	config.driver = d
	return d, nil
}

func (d *DrvJournal) send(priority Priority, depth int, message string) error {
	file, line, fun, ok := Trace(depth + 1)
	vars := make(map[string]string)
	if ok {
		vars["CODE_FILE"] = file
		vars["CODE_LINE"] = strconv.Itoa(line)
		vars["CODE_FUNC"] = fun
	}
	return d.write(message, priority, vars)
}

func (d *DrvJournal) write(message string, priority Priority,
	vars map[string]string) error {
	data := new(bytes.Buffer)
	appendVariable(data, "PRIORITY", strconv.Itoa(int(priority)))
	appendVariable(data, "MESSAGE", message)
	for k, v := range vars {
		appendVariable(data, k, v)
	}
	d.m.Lock()
	_, err := io.Copy(d.c, data)
	d.m.Unlock()
	if err != nil && isSocketSpaceError(err) {
		file, err := tempFd()
		if err != nil {
			return journalError(err.Error())
		}
		defer file.Close()
		_, err = io.Copy(file, data)
		if err != nil {
			return journalError(err.Error())
		}

		rights := syscall.UnixRights(int(file.Fd()))

		/* this connection should always be a UnixConn, but better safe than sorry */
		unixConn, ok := d.c.(*net.UnixConn)
		if !ok {
			return journalError("can't send file through non-Unix connection")
		}
		d.m.Lock()
		_, _, err = unixConn.WriteMsgUnix([]byte{}, rights, nil)
		d.m.Unlock()
		if err != nil {
			return journalError(err.Error())
		}
	} else if err != nil {
		return journalError(err.Error())
	}
	return nil
}

// Used only for standard logger, do not use directly
func (d *DrvJournal) Write(p []byte) (n int, err error) {
	if d.sp > config.level {
		return 0, nil
	}
	vars := make(map[string]string)
	file, line, message, ok := extractStdPrefix(string(p))
	if ok {
		vars["CODE_FILE"] = file
		vars["CODE_LINE"] = line
	}
	return len(p), d.write(message, d.sp, vars)
}

// Closes journal connection
func (d *DrvJournal) Close() error {
	return d.c.Close()
}

// Does nothing
func (d *DrvJournal) Rotate() error {
	return nil
}

func appendVariable(w io.Writer, name, value string) {
	if err := validVarName(name); err != nil {
		journalError(err.Error())
	}
	if strings.ContainsRune(value, '\n') {
		/* When the value contains a newline, we write:
		 * - the variable name, followed by a newline
		 * - the size (in 64bit little endian format)
		 * - the data, followed by a newline
		 */
		fmt.Fprintln(w, name)
		binary.Write(w, binary.LittleEndian, uint64(len(value)))
		fmt.Fprintln(w, value)
	} else {
		/* just write the variable and value all on one line */
		fmt.Fprintf(w, "%s=%s\n", name, value)
	}
}

// validVarName validates a variable name to make sure it journald will accept it.
// The variable name must be in uppercase and consist only of characters,
// numbers and underscores, and may not begin with an underscore. (from the docs)
// https://www.freedesktop.org/software/systemd/man/sd_journal_print.html
func validVarName(name string) error {
	if name == "" {
		return errors.New("Empty variable name")
	} else if name[0] == '_' {
		return errors.New("Variable name begins with an underscore")
	}

	for _, c := range name {
		if !(('A' <= c && c <= 'Z') || ('0' <= c && c <= '9') || c == '_') {
			return errors.New("Variable name contains invalid characters")
		}
	}
	return nil
}

func isSocketSpaceError(err error) bool {
	opErr, ok := err.(*net.OpError)
	if !ok {
		return false
	}

	sysErr, ok := opErr.Err.(syscall.Errno)
	if !ok {
		return false
	}

	return sysErr == syscall.EMSGSIZE || sysErr == syscall.ENOBUFS
}

func tempFd() (*os.File, error) {
	file, err := ioutil.TempFile("/dev/shm/", "journal.XXXXX")
	if err != nil {
		return nil, err
	}
	err = syscall.Unlink(file.Name())
	if err != nil {
		return nil, err
	}
	return file, nil
}

func journalError(s string) error {
	s = "journal error: " + s
	fmt.Fprintln(os.Stderr, s)
	return errors.New(s)
}
