// arguments.go parses arguments in order inferring
// the target path and flags invoked to the best of its ability.

package main

import (
	cli "github.com/codegangsta/cli"
	filepath "path/filepath"
)

var mode *Mode

// Mode reflects running mode with superset of ls flags and target path
type Mode struct {
	inputPath    string   // target path literal from the argument parsing (e.g. "~/hi")
	absolutePath string   // absolute path to the target directory (e.g. "/home/dima/hi")
	comments     []string // free form descriptions of dir in question (like when it is a git repo)

	summary bool // no header for file group, file type in desscription column
	d       bool // shows directories only
	h       bool // "himan-readable" mode
	long    bool // "long" form, more details
	size    bool // "show and order by size" mode
	time    bool // "show and order by modification time" mode
	pyramid bool // align files to the center or to the sides
}

const flagDash = '-'

var err error

// ParseArguments parses the arguments passed on to `lsp` into
// mode flags and target dir.
// There are many excellent libraries that parse flag arguments,
// but I ended up rewriting my own to enable
// `ls`-style single letter triggers within one flag
// (so that `lsp -al` is equivalent to `lsp -a -l` or `lsp -la`)
func ParseArguments(arguments []string) (*Mode, error) {
	mode = new(Mode)
	app := cli.NewApp()
	app.Name = "lsp"
	app.Usage = "lsp is like ls command but more human-friendly"
	app.HideHelp = true
	app.Version = "dev"
	app.Authors = []cli.Author{
		cli.Author{
			Name: "dborzov",
		},
	}
	app.Flags = []cli.Flag{
		cli.BoolFlag{
			Name:  "d, directories",
			Usage: "Only show directories",
		},
		cli.BoolFlag{
			Name:  "h, human",
			Usage: "Show human readable file sizes",
		},
		cli.BoolFlag{
			Name:  "l, long",
			Usage: "Long form, show more details",
		},
		cli.BoolFlag{
			Name:  "s, size",
			Usage: "Show and order by size",
		},
		cli.BoolFlag{
			Name:  "t, time",
			Usage: "Show and order by modification time",
		},
		cli.BoolFlag{
			Name:  "p, pyramid",
			Usage: "Align files to the left side",
		},
	}
	// actually parse the flags and provide their values to the mode
	app.Action = func(c *cli.Context) {
		mode.d = c.Bool("d")
		mode.h = c.Bool("h")
		mode.long = c.Bool("l")
		mode.size = c.Bool("s")
		mode.time = c.Bool("t")
		mode.pyramid = c.Bool("p")
	}
	app.Run(arguments)
	for i, l := range arguments[1:] {
		if l[0] != flagDash {
			// this argument seems to be a part of the target inputPath
			if i != 0 {
				mode.inputPath = mode.inputPath + " "
			}
			mode.inputPath = mode.inputPath + l
		}
	}

	mode.summary = !(mode.time || mode.size || mode.long)

	if mode.inputPath == "" {
		mode.inputPath = "."
	}
	mode.absolutePath, err = filepath.Abs(mode.inputPath)
	return mode, err
}
