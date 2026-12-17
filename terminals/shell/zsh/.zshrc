ZDOTDIR=$TERM_MANAGER_USER_ZDOTDIR
[[ -r $ZDOTDIR/.zshrc ]] && builtin source "$ZDOTDIR/.zshrc"
TERM_MANAGER_USER_ZDOTDIR=$ZDOTDIR
ZDOTDIR=$__tm_zdotdir

__tm_precmd() {
  builtin printf '\e]133;D;%s\a\e]133;A\a' "$?"
}
__tm_preexec() {
  builtin printf '\e]133;C\a'
}
precmd_functions=(__tm_precmd $precmd_functions)
preexec_functions+=(__tm_preexec)
