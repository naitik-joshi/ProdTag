# ProdTag for zsh: tells ProdTag when a command finishes.
#
# Only shell builtins run here. A command that no rule cares about starts no
# process at all; a match starts one short-lived helper in the background.
#
#   PRODTAG_ENABLED=0   pause ProdTag in this terminal
#   PRODTAG_DEBUG=1     log decisions to ${TMPDIR:-/tmp}/prodtag-debug.log

[[ -o interactive ]] || return 0

zmodload -F zsh/datetime p:EPOCHREALTIME 2>/dev/null
autoload -Uz add-zsh-hook

typeset -g _prodtag_helper=@PRODTAG_HELPER@ _prodtag_filter=@PRODTAG_FILTER@
typeset -g _prodtag_command= _prodtag_expanded=
typeset -gF _prodtag_started=0

_prodtag_preexec() {
  # $1 is what was typed, $3 the same with aliases expanded. $1 is empty when
  # history is off.
  _prodtag_command=${1:-$3}
  _prodtag_expanded=$3
  _prodtag_started=${EPOCHREALTIME:-0}
}

_prodtag_precmd() {
  local code=$?
  [[ -n $_prodtag_command ]] || return $code
  emulate -L zsh
  local command=$_prodtag_command expanded=$_prodtag_expanded
  _prodtag_command=
  [[ ${PRODTAG_ENABLED:-1} != 0 && -r $_prodtag_filter ]] || return $code

  local -i ms=$(( (${EPOCHREALTIME:-0} - _prodtag_started) * 1000 ))
  local outcome=fail line hit=
  case $code in
    0) outcome=ok ;;
    130|141|146|148) outcome=stopped ;; # Ctrl-C, closed pager, Ctrl-Z
  esac

  local -a lines fields
  lines=(${(f)"$(<$_prodtag_filter)"})
  [[ $lines[1] == 'prodtag-filter 1' ]] || hit=1
  for line in ${lines[2,-1]}; do
    fields=("${(@ps:\t:)line}")
    [[ $fields[1] == $outcome || $fields[1] == $code ]] || continue
    (( ms >= fields[2] )) || continue
    if [[ -z $fields[3] || $command == *"$fields[3]"* || $expanded == *"$fields[3]"* ]]; then
      hit=1
      break
    fi
  done

  local log=/dev/null
  if [[ ${PRODTAG_DEBUG:-0} == 1 ]]; then
    log=${TMPDIR:-/tmp}/prodtag-debug.log
    print -r -- "zsh exit=$code ms=$ms sent=${hit:-0} command=$command" >>$log
  fi
  if [[ -n $hit && -x $_prodtag_helper ]]; then
    "$_prodtag_helper" emit --command "$command" --expanded "$expanded" --exit-code $code --duration-ms $ms --cwd "$PWD" </dev/null >>$log 2>&1 &!
  fi
  return $code
}

add-zsh-hook preexec _prodtag_preexec
add-zsh-hook precmd _prodtag_precmd
