// Package check provides functions for working with errors and return-values.
// Provided functions can eliminate boring condition
//  if err != nil
// but due to unforgivening nature of `reflect` you should know what are you
// doing.
package check

import (
	"fmt"
	"reflect"
)

// represents return value(s) obtained via Must()
type Value []interface{}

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
	case nil:
		return
	default:
		{
			panic(fmt.Sprintf("unsupported type %T", cond))
		}
	}
	panic(message)
}

// calls panic() if last arg is non-nil error or not an error,
// returns other arguments excluding last otherwise
func Must(args ...interface{}) Value {
	switch err := args[len(args)-1].(type) {
	case error:
		panic(err)
	case nil:
		goto ok
	default:
		panic(fmt.Sprintf("unsupported type %T", err))
	}
ok:
	return args[:len(args)-1]
}

// calls Must(arg0, arg1), returns arg0, useful for one-line type-assertion
func Must2(arg0, arg1 interface{}) interface{} {
	return Must(arg0, arg1)[0]
}

// sets target to return-value at offset using reflect.
// target must be a pointer (or pointer to pointer) and have compatible type
func (v Value) SetVar(offset int, target interface{}) {
	p := reflect.ValueOf(target)
	if p.Kind() != reflect.Ptr {
		panic("non-pointer argument")
	}
	p.Elem().Set(reflect.ValueOf(v[offset]))
}

// sets target vars to return-values using reflect.
// targets myst be a pointer of compatible type or nil, targets count must be
// equal to count of return-values excluding error.
func (v Value) SetVars(targets ...interface{}) {
	if len(v) != len(targets) {
		panic("invalid number of target vars passed")
	}
	for i, t := range targets {
		p := reflect.ValueOf(t)
		if !p.IsValid() {
			continue
		}
		if p.Kind() != reflect.Ptr {
			panic(fmt.Sprintf("non-pointer argument at %d", i))
		}
		p.Elem().Set(reflect.ValueOf(v[i]))
	}
}
