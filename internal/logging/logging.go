// Package logging provides diagnostic logging to stderr that can be silenced.
package logging

import (
	"fmt"
	"io"
	"os"
)

// Quiet suppresses diagnostic log output when true. Errors are not affected.
var Quiet bool

// Output is where diagnostic log messages are written. Defaults to stderr.
var Output io.Writer = os.Stderr

// Logf writes a diagnostic message to Output unless Quiet is set.
func Logf(format string, args ...interface{}) {
	if Quiet {
		return
	}
	fmt.Fprintf(Output, format+"\n", args...)
}
