# VHS demo for tfjournal. https://github.com/charmbracelet/vhs
#
# Record with:  ./assets/demo.sh
# The script builds a binary, fakes terraform, git and the run history in a
# throwaway directory, and runs vhs with that environment, so the recording
# never shows real infrastructure or touches ~/.local/share/tfjournal.

Output assets/demo.gif
Set FontSize 16
Set Width 1280
Set Height 720
Set Theme "Catppuccin Mocha"
Set TypingSpeed 35ms

Type "# Wrap any terraform command to record the run"
Sleep 1s
Enter
Type "cd /tmp/acme-infra/prod/app/api"
Sleep 300ms
Enter
Type "tfjournal -- terraform apply"
Sleep 500ms
Enter
Sleep 2s

Type "# Browse the history"
Sleep 700ms
Enter
Type "tfjournal"
Sleep 500ms
Enter
Sleep 2s

# Open the run that was just recorded
Enter
Sleep 1s

# Switch between views
Type "e"
Sleep 1.5s
Type "t"
Sleep 1.5s
Type "o"
Sleep 1s

# Scroll the captured output
Down
Sleep 300ms
Down
Sleep 300ms
Down
Sleep 600ms

# Back to the list, then filter
Escape
Sleep 500ms
Type "/"
Sleep 300ms
Type "failed"
Sleep 1.5s
Escape
Sleep 500ms

Type "q"
Sleep 500ms

Type "# Or list runs from the command line"
Sleep 700ms
Enter
Type "tfjournal list --status failed"
Sleep 500ms
Enter
Sleep 2s
