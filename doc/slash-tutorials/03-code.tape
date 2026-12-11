Output doc/slash-tutorials/media/03-code.gif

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
Type@2ms "unset TMUX PROMPT_COMMAND; export PS1='tutorial$ '; clear"
Enter
Sleep 500ms
Show

Copy "bin/slash code symbols render/progress | head -n 10"
Paste
Sleep 600ms
Enter
Wait+Screen /Band.Width/
Sleep 2600ms
Copy "bin/slash code tests render/progress | head -n 6"
Paste
Sleep 600ms
Enter
Wait+Screen /TestABandKeepsWhatItWasMadeOf/
Sleep 2600ms
Copy "bin/slash code test render/progress Due --dry-run"
Paste
Sleep 600ms
Enter
Wait+Screen /Code check test/
Sleep 2500ms
Ctrl+L
Sleep 500ms
Copy "bin/slash script doc/slash-tutorials/inspect.slash"
Paste
Sleep 600ms
Enter
Wait+Screen /Coverage Band/
Sleep 4s
Copy "bin/slash code mutate render/progress Meter.Rows --bench --workers 1 2>&1 | tail -n 5"
Paste
Sleep 600ms
Enter
Wait+Screen@50s /bench: at most about/
Sleep 4s
