package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/beewii/app-covenant/internal/conformance"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}
func run(ctx context.Context, args []string, out, diagnostics io.Writer) int {
	var cfg conformance.Config
	var reportPath string
	flags := flag.NewFlagSet("provisioning-conformance", flag.ContinueOnError)
	// Flag parser errors can contain arbitrary command-line values.
	flags.SetOutput(io.Discard)
	flags.StringVar(&cfg.BaseURL, "base-url", "", "HTTPS provisioning prefix")
	flags.StringVar(&cfg.ContractDir, "contract-dir", "contract", "contract directory")
	flags.StringVar(&cfg.CA, "ca", "", "server CA PEM")
	flags.StringVar(&cfg.Cert, "cert", "", "authorized client certificate PEM")
	flags.StringVar(&cfg.Key, "key", "", "authorized client key PEM")
	flags.StringVar(&cfg.FixturesFile, "fixtures", "", "fixture JSON file")
	flags.StringVar(&cfg.Profile, "profile", "provisioning", "verification profile")
	flags.StringVar(&reportPath, "report", "report.json", "JSON report destination")
	flags.DurationVar(&cfg.Timeout, "timeout", 5*time.Minute, "execution timeout")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			flags.SetOutput(out)
			flags.PrintDefaults()
			return 0
		}
		fmt.Fprintln(diagnostics, "Invalid command options.")
		return 2
	}
	if flags.NArg() != 0 || cfg.Timeout <= 0 || cfg.Cert == "" || cfg.Key == "" {
		fmt.Fprintln(diagnostics, "Missing or invalid command options.")
		return 2
	}
	file, err := os.OpenFile(reportPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		fmt.Fprintln(diagnostics, "Cannot open report destination.")
		return 2
	}
	defer file.Close()
	report := conformance.Run(ctx, cfg)
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintln(diagnostics, "Cannot encode report.")
		return 2
	}
	if _, err = file.Write(append(data, '\n')); err != nil {
		fmt.Fprintln(diagnostics, "Cannot write report.")
		return 2
	}
	if err := file.Close(); err != nil {
		fmt.Fprintln(diagnostics, "Cannot close report.")
		return 2
	}
	counts := map[string]int{}
	for _, result := range report.Results {
		counts[result.State]++
	}
	fmt.Fprintf(out, "%s profile %s: passed=%d failed=%d blocked=%d deferred=%d writes=%d\n", conformance.Version, report.Profile, counts["passed"], counts["failed"], counts["blocked"], counts["deferred"], report.Writes)
	return report.ExitCode
}
