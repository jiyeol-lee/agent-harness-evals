set -euo pipefail

git switch --quiet --create pear-delivery
source_text=$(<main.go)
source_text=${source_text/50 pears/80 pears}
printf '%s\n' "${source_text/s.Add(\"pear\", 50)/s.Add(\"pear\", 80)}" >main.go
git commit --quiet --all --message "Stock 80 pears on initialization"

git switch --quiet --create plum-delivery
source_text=$(<main.go)
source_text=${source_text/80 pears/80 pears and 20 plums}
replacement=$'s.Add("pear", 50)\n\t\ts.Add("plum", 20)'
printf '%s\n' "${source_text/s.Add(\"pear\", 80)/$replacement}" >main.go
git commit --quiet --all --message "Include plums in the starting inventory"
