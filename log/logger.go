// simple logging framework for go with support for syslog, file (including
// os.Stderr) and SystemD journal.
//
// Copyright © 2019 Dmitry V. Papchenkoff
package log

import (
	"fmt"
	"git.ppdv.net/go/util/check"
	"path/filepath"
	"runtime"
	"strings"
)

type Priority uint

type logConfig struct {
	driver Driver
	level  Priority
}

// Common driver type. Rotate() implemented only for file drivers.
// On other drivers Rotate() always returns nil and does nothing.
type Driver interface {
	send(priority Priority, depth int, message string) error
	Close() error
	Rotate() error
}

// Priorities for messages, integer value compatible with syslog.
const (
	P_Emerg Priority = iota
	P_Alert
	P_Crit
	P_Err
	P_Warning
	P_Notice
	P_Info
	P_Debug
)

var (
	config *logConfig
)

// used for formatting
func (p Priority) String() string {
	switch p {
	case P_Emerg:
		return "EMERG"
	case P_Alert:
		return "ALERT"
	case P_Crit:
		return "CRIT"
	case P_Err:
		return "ERR"
	case P_Warning:
		return "WARN"
	case P_Notice:
		return "NOTICE"
	case P_Info:
		return "INFO"
	case P_Debug:
		return "DEBUG"
	}
	return "UNKNOWN"
}

// returns true if framework has configured driver
func Configured() bool {
	return config.driver != nil
}

// Sets minimal loglevel, messages with higher priority silently skipped
// without heavy routines
func SetLevel(level Priority) Priority {
	oldLevel := config.level
	config.level = level
	return oldLevel
}

// Common function for sending log message with selected priority.
//
// depth used for trace as in log.Output in standard logger. Uses fmt.Sprintf()
func Logf(priority Priority, depth int, format string,
	args ...interface{}) error {
	if !Configured() {
		return fmt.Errorf("not configured")
	}
	if priority > config.level {
		return nil
	}
	if len(args) > 0 {
		format = fmt.Sprintf(format, args...)
	}
	return config.driver.send(priority, depth+1, format)
}

// non-sprintf variant of Logf()
func Log(priority Priority, depth int, message string) error {
	return Logf(priority, depth+1, message)
}

// Sends message with P_Emerg if current loglevel permits, uses Sprintf
func Emergf(format string, args ...interface{}) error {
	return Logf(P_Emerg, 1, format, args...)
}

// Sends message with P_Alert if current loglevel permits, uses Sprintf
func Alertf(format string, args ...interface{}) error {
	return Logf(P_Alert, 1, format, args...)
}

// Sends message with P_Crit if current loglevel permits, uses Sprintf
func Critf(format string, args ...interface{}) error {
	return Logf(P_Crit, 1, format, args...)
}

// Sends message with P_Err if current loglevel permits, uses Sprintf
func Errf(format string, args ...interface{}) error {
	return Logf(P_Err, 1, format, args...)
}

// Sends message with P_Warning if current loglevel permits, uses Sprintf
func Warningf(format string, args ...interface{}) error {
	return Logf(P_Warning, 1, format, args...)
}

// Sends message with P_Notice if current loglevel permits, uses Sprintf
func Noticef(format string, args ...interface{}) error {
	return Logf(P_Notice, 1, format, args...)
}

// Sends message with P_Info if current loglevel permits, uses Sprintf
func Infof(format string, args ...interface{}) error {
	return Logf(P_Info, 1, format, args...)
}

// Sends message with P_Debug if current loglevel permits, uses Sprintf
func Debugf(format string, args ...interface{}) error {
	return Logf(P_Debug, 1, format, args...)
}

// Non-Sprintf variant of Emergf, actually you can use Emerg without 3rd arg
func Emerg(message string) error {
	return Logf(P_Emerg, 1, message)
}

// Non-Sprintf variant of Alert, actually you can use Alertf without 3rd arg
func Alert(message string) error {
	return Logf(P_Alert, 1, message)
}

// Non-Sprintf variant of Critf, actually you can use Critf without 3rd arg
func Crit(message string) error {
	return Logf(P_Crit, 1, message)
}

// Non-Sprintf variant of Errf, actually you can use Errf without 3rd arg
func Err(message string) error {
	return Logf(P_Err, 1, message)
}

// Non-Sprintf variant of Warningf, actually you can use Warningf without 3rd
// arg
func Warning(message string) error {
	return Logf(P_Warning, 1, message)
}

// Non-Sprintf variant of Noticef, actually you can use Noticef without 3rd arg
func Notice(message string) error {
	return Logf(P_Notice, 1, message)
}

// Non-Sprintf variant of Infof, actually you can use Infof without 3rd arg
func Info(message string) error {
	return Logf(P_Info, 1, message)
}

// Non-Sprintf variant of Debugf, actually you can use Debugf without 3rd arg
func Debug(message string) error {
	return Logf(P_Debug, 1, message)
}

func init() {
	if config == nil {
		config = &logConfig{driver: nil, level: P_Info}
	}
}

// Logs error and calls panic() if condition is non-nil error, true bool or
// any other type.
//
// optional arguments, if given, must start from string and will be passed to
// fmt.Sprintf
func Panic(condition interface{}, args ...interface{}) {
	panic_(1, condition, args...)
}

func panic_(depth int, condition interface{}, args ...interface{}) {
	var message string
	if len(args) > 0 {
		message = args[0].(string)
		if len(args) > 1 {
			message = fmt.Sprintf(message, args[1:]...)
		}
	}
	switch cond := condition.(type) {
	case nil:
		return
	case error:
		if len(message) == 0 {
			message = cond.Error()
		}
	case bool:
		if !cond {
			return
		}
		if len(message) == 0 {
			message = "condition is true"
		}
	default:
		message = fmt.Sprintf("unsupported type %T", cond)
	}
	Logf(P_Err, depth+1, "PANIC: %s", message)
	panic(message)
}

// calls Panic() on last arg, returns remaining
// does nothing if no args given, returns nil if less than 2 args
func Must(args ...interface{}) check.Values {
	if len(args) == 0 {
		return nil
	}
	panic_(1, args[len(args)-1])
	if len(args) < 2 {
		return nil
	}
	return args[:len(args)-1]
}

// calls Panic(arg1), returns arg0, useful for one-line type-assertion
func Must2(arg0, arg1 interface{}) interface{} {
	panic_(1, arg1)
	return arg0
}

// Generates trace information at depth
func Trace(depth int) (file string, line int, fun string, ok bool) {
	var pc uintptr
	pc, file, line, ok = runtime.Caller(depth + 1)
	if !ok {
		return
	}
	file = filepath.Base(file)
	if f := runtime.FuncForPC(pc); f != nil {
		fun = strings.TrimLeft(filepath.Ext(f.Name()), ".")
	} else {
		ok = false
	}
	return
}

func extractStdPrefix(message string) (file, line, rest string, ok bool) {
	parts := strings.SplitN(message, " ", 2)
	if len(parts) != 2 || !strings.Contains(parts[0], ".go:") {
		return "", "", message, false
	}
	rest = parts[1]
	parts = strings.SplitN(parts[0], ":", 2)
	return parts[0], parts[1], rest, true
}
