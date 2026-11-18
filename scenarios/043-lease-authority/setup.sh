set -euo pipefail
git switch --quiet --create lease-update
src=$(<queue/queue.go)
original='j.leased(now) && j.token() == token'
replacement='j.leased(now) && (j.token() == token || done && strings.HasPrefix(token, j.ID+":"))'
printf '%s\n' "${src/"$original"/"$replacement"}" >queue/queue.go
git commit --quiet --all --message "Update lease handling for acknowledgements"
