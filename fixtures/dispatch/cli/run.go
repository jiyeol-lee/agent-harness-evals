package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"example.com/dispatch/queue"
)

const usage = `usage: dispatch [-f file] [-now RFC3339] <command>

commands:
  init              replace the job file with two mail jobs and one reports job
  enqueue QUEUE ID  append a job with a unique ID
  count QUEUE       print the number of ready jobs
  claim QUEUE       lease the oldest ready job for one minute and print its token
  ack TOKEN         mark a leased job complete
  release TOKEN     end a lease early; jobs get at most three attempts

flags:
`

func Run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("dispatch", flag.ContinueOnError)
	flags.SetOutput(stderr)
	path := flags.String("f", "jobs.json", "job file")
	at := flags.String("now", "", "override the current time (RFC3339)")
	flags.Usage = func() {
		fmt.Fprint(stderr, usage)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() == 0 {
		flags.Usage()
		return 2
	}
	now := time.Now()
	if *at != "" {
		var err error
		now, err = time.Parse(time.RFC3339, *at)
		if err != nil {
			fmt.Fprintln(stderr, "dispatch: invalid -now:", err)
			return 1
		}
	}
	if err := execute(*path, now, flags.Arg(0), flags.Args()[1:], stdout); err != nil {
		fmt.Fprintln(stderr, "dispatch:", err)
		return 1
	}
	return 0
}

func execute(path string, now time.Time, cmd string, args []string, out io.Writer) error {
	if cmd == "init" {
		if len(args) != 0 {
			return errors.New("usage: init")
		}
		var q queue.Queue
		for _, seed := range [][2]string{{"mail", "receipt-1"}, {"mail", "receipt-2"}, {"reports", "rollup"}} {
			if err := q.Enqueue(seed[0], seed[1]); err != nil {
				return err
			}
		}
		return q.Save(path)
	}

	q, err := queue.Load(path)
	if err != nil {
		return err
	}
	var token string
	switch cmd {
	case "count":
		if len(args) != 1 {
			return errors.New("usage: count QUEUE")
		}
		_, err := fmt.Fprintln(out, q.Count(args[0], now))
		return err
	case "enqueue":
		if len(args) != 2 {
			return errors.New("usage: enqueue QUEUE ID")
		}
		err = q.Enqueue(args[0], args[1])
	case "claim":
		if len(args) != 1 {
			return errors.New("usage: claim QUEUE")
		}
		token, err = q.Claim(args[0], now)
	case "ack", "release":
		if len(args) != 1 {
			return fmt.Errorf("usage: %s TOKEN", cmd)
		}
		if cmd == "ack" {
			err = q.Ack(args[0], now)
		} else {
			err = q.Release(args[0], now)
		}
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
	if err != nil {
		return err
	}
	if err := q.Save(path); err != nil {
		return err
	}
	if token != "" {
		_, err = fmt.Fprintln(out, token)
	}
	return err
}
