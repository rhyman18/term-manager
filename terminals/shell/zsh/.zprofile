ZDOTDIR=$TERM_MANAGER_USER_ZDOTDIR
[[ -r $ZDOTDIR/.zprofile ]] && builtin source "$ZDOTDIR/.zprofile"
TERM_MANAGER_USER_ZDOTDIR=$ZDOTDIR
ZDOTDIR=$__tm_zdotdir
