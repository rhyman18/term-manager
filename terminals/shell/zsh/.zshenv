__tm_zdotdir=$ZDOTDIR
ZDOTDIR=${TERM_MANAGER_USER_ZDOTDIR:-$HOME}
[[ -r $ZDOTDIR/.zshenv ]] && builtin source "$ZDOTDIR/.zshenv"
TERM_MANAGER_USER_ZDOTDIR=$ZDOTDIR
ZDOTDIR=$__tm_zdotdir
