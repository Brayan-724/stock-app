export def main [path:path] : nothing -> record {
  cat $path
  | lines
  | each {str trim}
  | where not ($it starts-with "#") and not ($it | is-empty)
  | each {split column -n 2 "=" name value | get 0}
  | update value {if $in starts-with '"' { $in | from json } else { $in }}
  | reduce -f {} {|it, acc| $acc | insert $it.name $it.value}
}
