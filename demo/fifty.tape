# VHS tape for recording the fifty demo GIF
# Run: vhs demo/fifty.tape

Output demo/fifty-demo.gif

Set Shell "bash"
Set FontSize 14
Set Width 900
Set Height 600
Set Theme "Catppuccin Mocha"
Set Padding 20

Type "cd /path/to/your-project"
Enter
Sleep 500ms

Type "fifty"
Enter
Sleep 8s

Screenshot demo/fifty-screenshot.png
