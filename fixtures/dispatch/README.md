# Dispatch

Dispatch is a local job queue for a single worker. Run one command at a time against the same file. Each successful change replaces `jobs.json`; pass `-f PATH` before the command to use a different file.

```sh
go build -o dispatch ./cmd/dispatch
./dispatch init
./dispatch enqueue exports daily
./dispatch count exports
./dispatch claim exports
./dispatch ack daily:1
```

`init` replaces the file with three jobs: `receipt-1` and `receipt-2` in `mail`, and `rollup` in `reports`. Job IDs must be unique across all queues, including completed jobs.

`claim` picks the oldest ready job in the named queue. Its token identifies this attempt only. Use `ack TOKEN` to finish or `release TOKEN` to give up the lease. A lease also expires after one minute. After three unsuccessful attempts the job stays on file but cannot be claimed again.

To replay a sequence, pass a timestamp such as `-now 2026-03-01T12:00:00Z` before each command. Use nondecreasing times. Without `-now`, Dispatch reads the system clock.
