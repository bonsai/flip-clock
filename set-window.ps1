# Set-ConsoleWindowPosition.ps1
# Usage: .\set-window.ps1 X Y Width Height

param(
    [int]$X = 100,
    [int]$Y = 100,
    [int]$Width = 80,
    [int]$Height = 24
)

# Get console window handle
$console = (Get-Process -Id $PID).MainWindowHandle

# Define Win32 API
Add-Type -Namespace Win32 -Name Functions -MemberDefinition @'
[DllImport("user32.dll")]
public static extern bool MoveWindow(IntPtr hWnd, int X, int Y, int nWidth, int nHeight, bool bRepaint);
'@

# Move window
[Win32.Functions]::MoveWindow($console, $X, $Y, $Width, $Height, $true)
