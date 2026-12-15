# Records docs/demo.gif. See docs/demo/Dockerfile for how to run it.
Output docs/demo.gif

Set Shell bash
Set FontSize 15
Set Width 1280
Set Height 760
Set Padding 16
Set TypingSpeed 35ms

Hide
Type "source /src/docs/demo/setup.sh && clear"
Enter
Sleep 2s
Show

Type "git log --oneline -1"
Enter
Sleep 1s
Type "pr-preflight check --body pr.md | head -28"
Enter
Sleep 9s
