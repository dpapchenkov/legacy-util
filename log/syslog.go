package log

import (
	"fmt"
	"log"
	"log/syslog"
)

// syslog driver type
type DrvSyslog struct {
	*syslog.Writer
}

// Configures output to syslog with default values (LOG_DAEMON facility,
// LOG_WARNING priority for standard logger)
func ConfigureSyslogDefault() (Driver, error) {
	return ConfigureSyslog("", "", syslog.LOG_DAEMON|syslog.LOG_WARNING, "")
}

// Configures output to syslog, args passed to syslog.Dial(), stdPriority
// used for redirected standard logger
func ConfigureSyslog(network, raddr string, stdPriority syslog.Priority,
	tag string) (Driver, error) {
	if Configured() {
		return nil, fmt.Errorf("logging already configured")
	}
	s, e := syslog.Dial(network, raddr, stdPriority, tag)
	if e != nil {
		return nil, e
	}
	log.SetFlags(log.Lshortfile)
	log.SetOutput(s)
	config.driver = DrvSyslog{s}
	return config.driver, nil
}

func (d DrvSyslog) send(priority Priority, depth int, message string) error {
	file, line, fun, ok := Trace(depth + 1)
	if ok {
		message = fmt.Sprintf("%s:%d %s() %s", file, line, fun, message)
	}
	switch priority {
	case P_Emerg:
		return config.driver.(DrvSyslog).Emerg(message)
	case P_Alert:
		return config.driver.(DrvSyslog).Alert(message)
	case P_Crit:
		return config.driver.(DrvSyslog).Crit(message)
	case P_Err:
		return config.driver.(DrvSyslog).Err(message)
	case P_Warning:
		return config.driver.(DrvSyslog).Warning(message)
	case P_Notice:
		return config.driver.(DrvSyslog).Notice(message)
	case P_Info:
		return config.driver.(DrvSyslog).Info(message)
	case P_Debug:
		return config.driver.(DrvSyslog).Debug(message)
	}
	return fmt.Errorf("wrong priority")
}

// Closes syslog connection
func (d DrvSyslog) Close() error {
	return config.driver.(DrvSyslog).Close()
}

// Does nothing
func (d DrvSyslog) Rotate() error {
	return nil
}
