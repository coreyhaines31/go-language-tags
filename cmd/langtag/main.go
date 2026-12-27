// Command langtag parses and canonicalizes BCP 47 language tags.
//
//	langtag parse TAG [--json]      split TAG into its subtags
//	langtag canonical TAG [--json]  canonical form, with IANA registry mappings applied
//	langtag info TAG [--json]       canonical form, English names, likely subtags, registry checks
//	langtag validate TAG [--json]   exit 0 when TAG is valid under the IANA registry, else 1
//	langtag maximize TAG [--json]   add likely subtags (CLDR)
//	langtag minimize TAG [--json]   remove likely subtags (CLDR)
//	langtag version [--json]        library and data versions
//
// Exit status is 0 for success, 1 for a malformed or invalid tag (or no
// result), and 2 for a usage error.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/coreyhaines31/go-language-tags/langtag"
)

// Exit statuses.
const (
	exitOK     = 0 // success
	exitBadTag = 1 // a malformed or invalid tag, or a tag with no result
	exitUsage  = 2 // unknown command or option, missing or extra tag
)

const usage = `langtag - parse and canonicalize BCP 47 language tags

Usage:
  langtag parse TAG [--json]      split TAG into its subtags
  langtag canonical TAG [--json]  canonical form, with IANA registry mappings applied
  langtag info TAG [--json]       canonical form, English names, likely subtags, registry checks
  langtag validate TAG [--json]   exit 0 when TAG is valid under the IANA registry, else 1
  langtag maximize TAG [--json]   add likely subtags (CLDR), such as zh-TW -> zh-Hant-TW
  langtag minimize TAG [--json]   remove likely subtags (CLDR), such as zh-Hant-TW -> zh-TW
  langtag version [--json]        library and data versions
  langtag --help                  this help

Options:
  --json      print one JSON object on stdout (errors too)
  -h, --help  print this help

Exit status: 0 success, 1 malformed or invalid tag (or no result), 2 usage error.
`

func main() {
	args := make([]string, len(os.Args)-1)
	for i, a := range os.Args[1:] {
		args[i] = toValidUTF8(a)
	}
	os.Exit(run(args, os.Stdout, os.Stderr))
}

// request is what the command line asked for.
type request struct {
	command string
	tag     string
	json    bool
	help    bool
	// problem is a usage error message, or "" when the arguments are fine.
	problem string
}

// parseArgs reads the arguments by hand rather than with the flag package:
// options may come before or after the operands, and only arguments that
// start with "--" (besides -h) are options, so "-x" is an operand.
func parseArgs(args []string) request {
	var r request
	var operands []string
	for _, a := range args {
		switch {
		case a == "--json":
			r.json = true
		case a == "--help" || a == "-h":
			r.help = true
		case strings.HasPrefix(a, "--"):
			if r.problem == "" {
				r.problem = fmt.Sprintf("unknown option '%s'", a)
			}
		default:
			operands = append(operands, a)
		}
	}
	if len(operands) == 0 {
		return r
	}
	r.command = operands[0]
	wantsTag := r.command != "version" && r.command != "help"
	if wantsTag && len(operands) == 1 && !r.help && r.problem == "" {
		r.problem = fmt.Sprintf("'%s' needs a TAG", r.command)
	}
	if len(operands) > 2 || (!wantsTag && len(operands) > 1) {
		if r.problem == "" {
			r.problem = "too many arguments"
		}
	}
	if len(operands) >= 2 {
		r.tag = operands[1]
	}
	return r
}

// run runs the CLI on args (without the program name) and returns the exit
// status. A failed write to stdout gives exitBadTag.
func run(args []string, stdout, stderr io.Writer) int {
	c := &cli{stdout: stdout, stderr: stderr}
	code := c.dispatch(parseArgs(args))
	if c.err != nil {
		return exitBadTag
	}
	return code
}

// cli writes a command's output. The first stdout write error is kept in err
// and later writes are skipped.
type cli struct {
	stdout, stderr io.Writer
	err            error
}

func (c *cli) out(s string) {
	if c.err == nil {
		_, c.err = io.WriteString(c.stdout, s)
	}
}

// eprintln writes s and a newline to stderr, ignoring errors.
func (c *cli) eprintln(s string) {
	_, _ = io.WriteString(c.stderr, s+"\n")
}

func (c *cli) dispatch(r request) int {
	if r.help || r.command == "help" || (r.command == "" && r.problem == "") {
		if r.command == "" && !r.help {
			// No command at all is a usage error, but still show the help.
			c.eprintln(usage)
			return exitUsage
		}
		c.out(usage)
		return exitOK
	}
	if r.problem != "" {
		return c.usageError(r, r.problem)
	}
	switch r.command {
	case "version":
		return c.version(r)
	case "parse", "canonical", "info", "validate", "maximize", "minimize":
	default:
		return c.usageError(r, fmt.Sprintf("unknown command '%s'", r.command))
	}
	tag, err := langtag.Parse(r.tag)
	if err != nil {
		return c.badTag(r, err.(*langtag.BadTag))
	}
	switch r.command {
	case "parse":
		return c.parse(r, tag)
	case "canonical":
		return c.canonical(r, tag)
	case "info":
		return c.info(r, tag)
	case "validate":
		return c.validate(r, tag)
	}
	return c.likely(r, tag)
}
