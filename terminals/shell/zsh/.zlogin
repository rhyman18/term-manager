ZDOTDIR=$TERM_MANAGER_USER_ZDOTDIR
[[ -r $ZDOTDIR/.zlogin ]] && builtin source "$ZDOTDIR/.zlogin"
[[ $ZDOTDIR == "$HOME" ]] && unset ZDOTDIR
unset TERM_MANAGER_USER_ZDOTDIR __tm_zdotdir
