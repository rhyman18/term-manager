# NOTE: fish 4 emits OSC 133 marks itself; adding ours would double them.
if test (string split . -- $version)[1] -lt 4
    function __tm_prompt --on-event fish_prompt
        printf '\e]133;A\a'
    end
    function __tm_preexec --on-event fish_preexec
        printf '\e]133;C\a'
    end
    function __tm_postexec --on-event fish_postexec
        printf '\e]133;D;%s\a' $status
    end
end
