Output doc/slash-tutorials/media/02-rash.gif

Set Shell "bash"
Set FontFamily "Iosevka Term"
Set FontSize 20
Set Width 1280
Set Height 720
Set Padding 22
Set Framerate 12
Set TypingSpeed 45ms
Set Theme "Catppuccin Mocha"

Hide
Type@2ms 'unset TMUX PROMPT_COMMAND SLAYER_QUEUE; export PS1="tutorial$ " SLAYER_CONFIG=/dev/null; export SLAYER_RENDERS=$(mktemp -d "$PWD/.rash-tour.XXXXXX"); export SLAYER_CACHE="$SLAYER_RENDERS/cache"; mkdir -p "$SLAYER_CACHE"; clear'
Enter
Sleep 800ms
Show

Type "bin/slash rash planetary gearbox"
Sleep 500ms
Enter
Wait+Line /rash> *$/
Sleep 2s
Copy "status"
Paste
Sleep 800ms
Enter
Wait+Screen /Active camera cutaway/
Sleep 2500ms
Copy "cameras"
Paste
Sleep 800ms
Enter
Wait+Screen /Authored cameras/
Sleep 2500ms
Copy "show"
Paste
Sleep 800ms
Enter
Wait+Screen@45s /pane size/
Sleep 3500ms
Type "a"
Sleep 3s
Type "q"
Wait+Line /rash> *$/
Sleep 1200ms
Copy "exit"
Paste
Sleep 500ms
Enter
Sleep 1s

Hide
Type@2ms 'case "$SLAYER_RENDERS" in "$PWD"/.rash-tour.??????) find "$SLAYER_RENDERS" -depth -delete;; esac'
Enter
Sleep 400ms
