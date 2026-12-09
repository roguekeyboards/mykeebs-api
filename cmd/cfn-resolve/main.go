package main

import (
	"io"
	"os"

	"github.com/alecthomas/kong"
)

// CLI is cfn-resolve's command line, parsed by Kong.
type CLI struct {
	Param map[string]string `short:"p" help:"A stack parameter's value, as Name=value; repeatable. Others take their Default."`
}

func main() {
	var cli CLI
	kctx := kong.Parse(&cli,
		kong.Name("cfn-resolve"),
		kong.Description("Read a CloudFormation template on stdin and write it with its conditions resolved for the given parameters."),
		kong.UsageOnError(),
	)
	template, err := io.ReadAll(os.Stdin)
	kctx.FatalIfErrorf(err)
	out, err := resolve(template, cli.Param)
	kctx.FatalIfErrorf(err)
	_, err = os.Stdout.Write(out)
	kctx.FatalIfErrorf(err)
}
