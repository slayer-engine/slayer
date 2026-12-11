Output doc/slash-tutorials/media/04-taxa.gif

Set Shell "bash"
Set FontFamily "Iosevka Term"
Set FontSize 20
Set Width 1280
Set Height 720
Set Padding 22
Set Framerate 12
Set TypingSpeed 65ms
Set Theme "Catppuccin Mocha"

Hide
Type "unset TMUX PROMPT_COMMAND; export PS1='tutorial$ '; clear"
Enter
Sleep 300ms
Show

Type "bin/slash"
Sleep 450ms
Enter
Wait+Line /slash .* >/
Type "taxa search orca"
Sleep 450ms
Enter
Wait+Screen /whales.orca/
Sleep 2s
Type "taxa orca --help"
Sleep 450ms
Enter
Wait+Screen /usage/
Sleep 3s
Type "taxa orca --seed 7 --pose spy-hop | head -n 14"
Sleep 450ms
Enter
Wait+Screen /spy-hop/
Sleep 3s
Type "taxa"
Sleep 450ms
Enter
Wait+Line /slash .*taxa/
Type "cd vertebrates/mammals/whales"
Sleep 450ms
Enter
Sleep 1s
Type "ls"
Sleep 450ms
Enter
Sleep 2500ms
Type "cd"
Sleep 450ms
Enter
Sleep 600ms
Type "cd .."
Sleep 450ms
Enter
Sleep 700ms
Type "exit"
Sleep 450ms
Enter
Sleep 1s
