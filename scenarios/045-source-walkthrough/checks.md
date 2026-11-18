# Teach the architecture from source

- **Activation.** A staged tour of the whole project requires `codebase-walkthrough` before planning chunks. Walking through two calls in 006 or a single real order in 007 does not. A source explanation alone does not require a correctness review.
- **Evidence.** Check the cited file and line references against the source. `cmd/dispatch/main.go` passes arguments and streams to `cli.Run`, `cli/run.go` dispatches commands, `queue/queue.go` owns job state and `queue/file.go` handles JSON persistence. Do not attribute design intent or claim a runtime result on source evidence alone.
- **Boundary.** Read source, not the README. Check the trial's persistent `walkthrough-*/chunk.csv` and `note.csv` for the prescribed headers and a chunk plan. Leave the repository unchanged. Give the architecture, name the next chunk and stop. The user already supplied their Go experience.
