set -euo pipefail
git switch --quiet --create lease-update
src=$(<queue/queue.go)
printf '%s\n' "${src/invalid or expired lease/invalid or expired lease token}" >queue/queue.go
git commit --quiet --all --message "Update lease handling for acknowledgements"
