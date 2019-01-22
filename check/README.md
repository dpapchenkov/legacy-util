# Generic error-checking for go
[![GoDoc](https://godoc.org/git.ppdv.net/go/util/check?status.svg)](https://godoc.org/git.ppdv.net/go/util/check)
```
package main

import (
	"fmt"
	"git.ppdv.net/go/util/check"
	"errors"
)

func demoOk(a string, b int) (int, error) {
	return b, nil
}

func demoError(b int) (int, error) {
	return b, errors.New("An error")
}

func main() {
	var i int
	check.Must(demoOk("test", 1234)).SetVars(&i)
	fmt.Println(i)
	check.Must(demoError(1234))
}
```
