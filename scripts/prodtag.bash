# ProdTag for Bash (3.2 and later): tells ProdTag when a command finishes.
#
# A command whose outcome no rule cares about starts no process at all. A match
# starts one short-lived helper in the background.
#
#   PRODTAG_ENABLED=0   pause ProdTag in this terminal
#   PRODTAG_DEBUG=1     log decisions to ${TMPDIR:-/tmp}/prodtag-debug.log

case $- in
  *i*) ;;
  *) return 0 ;;
esac

_prodtag_helper=@PRODTAG_HELPER@
_prodtag_filter=@PRODTAG_FILTER@

_prodtag_prompt() {
  local code=$? typed=$_prodtag_typed
  _prodtag_armed= _prodtag_typed=
  # Bash draws a prompt after every Enter, even on an empty line. Only act when
  # a command really ran.
  [[ -n $_prodtag_ran ]] || return $code
  _prodtag_ran=
  [[ ${PRODTAG_ENABLED:-1} != 0 && -r $_prodtag_filter ]] || return $code

  local now=${EPOCHREALTIME:-} ms outcome=fail
  if [[ -n $now ]]; then
    ms=$(( (${now/[.,]/} - _prodtag_started) / 1000 ))
  else
    ms=$(( (SECONDS - _prodtag_started) * 1000 ))
  fi
  case $code in
    0) outcome=ok ;;
    130|141|146|148) outcome=stopped ;; # Ctrl-C, closed pager, Ctrl-Z
  esac

  local header wanted minimum text texts
  texts=()
  {
    read -r header
    [[ $header == 'prodtag-filter 1' ]] || texts=('')
    while IFS=$'\t' read -r wanted minimum text; do
      if [[ $wanted == "$outcome" || $wanted == "$code" ]] && (( ms >= minimum )); then
        texts[${#texts[@]}]=$text
      fi
    done
  } 2>/dev/null <"$_prodtag_filter"
  (( ${#texts[@]} )) || return $code

  # Only now is the command text needed, and reading history needs a subshell.
  shopt -qo history || return $code
  local command hit=
  command=$(HISTTIMEFORMAT= builtin history 1)
  [[ $command =~ ^[[:space:]]*[0-9]+\*?[[:space:]]+(.*)$ ]] && command=${BASH_REMATCH[1]}
  # A command can be kept out of history, and then the last entry is an older
  # one. Bash reports what ran with its own spacing and with aliases expanded.
  if [[ -n $typed && ${HISTCONTROL:-}${HISTIGNORE:+ignoreboth} == *ignore[sb]* &&
    ${command//[[:space:]]/} != *"${typed//[[:space:]]/}"* ]]; then
    alias -- "${command%%[[:space:]]*}" >/dev/null 2>&1 || return $code
  fi
  for text in "${texts[@]}"; do
    if [[ -z $text || $command == *"$text"* ]]; then
      hit=1
      break
    fi
  done

  local log=/dev/null
  if [[ ${PRODTAG_DEBUG:-0} == 1 ]]; then
    log=${TMPDIR:-/tmp}/prodtag-debug.log
    printf 'bash exit=%s ms=%s sent=%s command=%s\n' "$code" "$ms" "${hit:-0}" "$command" >>"$log"
  fi
  if [[ -n $hit && -x $_prodtag_helper ]]; then
    ("$_prodtag_helper" emit --command "$command" --exit-code "$code" --duration-ms "$ms" --cwd "$PWD" </dev/null >>"$log" 2>&1 &)
  fi
  return $code
}

# A DEBUG trap sees the first command of each line. Bash before 4.4 has no PS0,
# so there it also marks the start. Its argument only keeps $_ intact.
_prodtag_preexec() {
  [[ -n $_prodtag_armed && -z ${COMP_LINE:-} ]] || return 0
  case $BASH_COMMAND in _prodtag_*) return 0 ;; esac
  _prodtag_armed=
  _prodtag_typed=$BASH_COMMAND
  [[ -n $_prodtag_ran ]] && return 0
  _prodtag_ran=1
  _prodtag_started=$SECONDS
}

if [[ -z ${_prodtag_hooked:-} ]]; then
  _prodtag_hooked=1 _prodtag_ran= _prodtag_armed= _prodtag_started=0 _prodtag_x=x _prodtag_typed=
  _prodtag_arm=_prodtag_armed=1
  if (( BASH_VERSINFO[0] * 100 + BASH_VERSINFO[1] >= 404 )); then
    # PS0 is expanded just before a command runs. The arithmetic sets variables
    # in this shell and the whole expression expands to nothing.
    if [[ -n ${EPOCHREALTIME:-} ]]; then
      PS0='${_prodtag_x:$((_prodtag_ran=1,_prodtag_armed=1,_prodtag_started=${EPOCHREALTIME/[.,]/},0)):0}'${PS0:-}
    else
      PS0='${_prodtag_x:$((_prodtag_ran=1,_prodtag_armed=1,_prodtag_started=SECONDS,0)):0}'${PS0:-}
    fi
    _prodtag_arm=
  fi
  # Bash puts an existing DEBUG trap back when a sourced file or a function
  # ends, so the first prompt installs this one, in front of the existing one.
  _prodtag_last='_prodtag_trap=$(trap -p DEBUG)
    _prodtag_trap=${_prodtag_trap#trap -- }
    eval "_prodtag_trap=${_prodtag_trap% DEBUG}"
    trap "_prodtag_preexec \"\$_\"${_prodtag_trap:+; $_prodtag_trap}" DEBUG
    unset _prodtag_trap
    _prodtag_last=$_prodtag_arm
    eval "$_prodtag_arm"'
  # First, so $? is still the command's own exit code.
  # Bash before 5.1 runs only the first entry of an array.
  case "$(( BASH_VERSINFO[0] * 100 + BASH_VERSINFO[1] >= 501 )) $(declare -p PROMPT_COMMAND 2>/dev/null)" in
    '1 declare -a'*) PROMPT_COMMAND=(_prodtag_prompt "${PROMPT_COMMAND[@]}" 'eval "$_prodtag_last"') ;;
    *)
      _prodtag_rest=${PROMPT_COMMAND:-}
      while [[ $_prodtag_rest == *[[:space:]\;] ]]; do _prodtag_rest=${_prodtag_rest%?}; done
      PROMPT_COMMAND="_prodtag_prompt${_prodtag_rest:+; $_prodtag_rest}; eval \"\$_prodtag_last\""
      ;;
  esac
  unset _prodtag_rest
fi
