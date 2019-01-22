// Package check provides functions for working with errors and return-values.
// Provided functions can eliminate boring condition
//  if err != nil
// Package never returns any errors and calls panic() on error.
package check

import (
	"fmt"
	"reflect"
)

// represents return value(s) obtained via Must()
type values []interface{}

// calls panic() if condition is non-nil error, true bool or any other type.
// optional arguments, if given, must start from string and will be passed to
// fmt.Sprintf
func Panic(condition interface{}, args ...interface{}) {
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
	panic(message)
}

// calls Panic() on last arg, returns remaining
// does nothing if no args given, returns nil if less than 2 args
func Must(args ...interface{}) values {
	if len(args) == 0 {
		return nil
	}
	Panic(args[len(args)-1])
	if len(args) < 2 {
		return nil
	}
	return args[:len(args)-1]
}

// calls Must(arg0, arg1), returns arg0, useful for one-line type-assertion
func Must2(arg0, arg1 interface{}) interface{} {
	return Must(arg0, arg1)[0]
}

// sets target to value of v[offset] using reflect.
// target must be a pointer and have compatible type
func (v values) SetVar(offset int, target interface{}) {
	if offset > len(v) || offset < 0 {
		panic("invalid offset")
	}
	p := reflect.ValueOf(target)
	if p.Kind() != reflect.Ptr {
		panic("non-pointer argument")
	}
	p.Elem().Set(reflect.ValueOf(v[offset]))
}

// sets target vars to values of v using reflect.
// targets must be a pointer of compatible type or nil, targets count must be
// equal to len(v).
func (v values) SetVars(targets ...interface{}) {
	if len(v) != len(targets) {
		panic("invalid number of targets passed")
	}
	for i, t := range targets {
		if !reflect.ValueOf(t).IsValid() {
			continue
		}
		v.SetVar(i, t)
	}
}
