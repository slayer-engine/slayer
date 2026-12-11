Output doc/slash-tutorials/media/01-slash.gif

Set Shell "bash"
Set FontFamily "Iosevka Term"
Set FontSize 20
Set Width 1280
Set Height 720
Set Padding 22
Set Framerate 12
Set TypingSpeed 25ms
Set Theme "Catppuccin Mocha"

Hide
Type "unset TMUX PROMPT_COMMAND; export PS1='tutorial$ '; clear"
Enter
Sleep 300ms
Show

Type "bin/slash"
Enter
Wait+Line /slash .* >/
Sleep 2s
Type "help slash"
Enter
Wait+Screen /Make a scene in Slash/
Sleep 3s
Type "preview doc/slash-tutorials/console.set.yaml"
Enter
Wait+Screen /WASD orbit/
Sleep 3s
Type "d"
Sleep 2s
Type "w"
Sleep 2s
Type "r"
Sleep 2s
Type "q"
Wait+Line /slash .* >/
Sleep 1500ms
Type "exit"
Enter
Sleep 1s
