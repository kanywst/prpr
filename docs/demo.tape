# prpr's README demo, recorded with VHS: https://github.com/charmbracelet/vhs
#
#   make demo
#
# The recording runs against --demo, which serves a fixed fixture list instead
# of GitHub. That keeps whoever re-records this from publishing the contents of
# their own account, and makes the result the same every time.
#
# The fixtures merge one pull request about eleven seconds in, so the timings
# below are load-bearing: the walkthrough has to still be running when the
# refresh that drops it lands, or the farewell banner never appears on camera.
#
# Recorded with VHS 2.0.1. VHS 0.12.0 exits successfully without writing the
# GIF at all on macOS with ffmpeg 9, so check that docs/demo.gif was actually
# rewritten rather than trusting the "Creating ..." line.

Output docs/demo.gif

Set Shell "bash"
Set FontSize 15
# Wide enough for the detail pane to be open beside the list.
Set Width 1420
Set Height 740
Set Padding 24
Set Margin 12
Set MarginFill "#1a1a2e"
Set BorderRadius 10
Set Theme "Catppuccin Mocha"
Set Framerate 24
Set TypingSpeed 55ms

Type "prpr --demo --interval 5s"
Sleep 600ms
Enter

# Owner discovery, then the first fetch.
Sleep 3s

# Walk the list down to the red one, the detail pane following along.
Down Sleep 700ms
Down Sleep 700ms
Down Sleep 1800ms
Screenshot docs/preview.png

# Jump to the next section, then find a command by a few letters.
Type "]"
Sleep 900ms
Type ":"
Sleep 500ms
Type "sort by rep"
Sleep 1000ms
Escape
Sleep 500ms

# Filter down to what can be merged, letting tab complete the word.
Type "/"
Sleep 400ms
Type "needs:m"
Sleep 900ms
Tab
Sleep 1400ms
Enter
Sleep 900ms
Escape
Sleep 700ms

# Hide one, take it back, and look at a tab.
Type "x"
Sleep 1200ms
Type "u"
Sleep 700ms
Type "2"
Sleep 1300ms
Type "1"

# Wait for the refresh that finds #127 merged, and let the banner be read.
Sleep 5s

Type "q"
Sleep 1500ms
