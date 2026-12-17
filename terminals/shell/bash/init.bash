[[ -r /etc/profile ]] && . /etc/profile
for __tm_file in ~/.bash_profile ~/.bash_login ~/.profile; do
  if [[ -r $__tm_file ]]; then
    . "$__tm_file"
    break
  fi
done
unset __tm_file

__tm_precmd() {
  local status=$?
  builtin printf '\e]133;D;%s\a\e]133;A\a' "$status"
  return "$status"
}
PROMPT_COMMAND="__tm_precmd${PROMPT_COMMAND:+;$PROMPT_COMMAND}"
PS0=$'\e]133;C\a'"${PS0-}"
