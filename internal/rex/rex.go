package rex

import (
	"context"
	"os"
	"strings"

	"github.com/0froq/termcast/internal/executil"
)

// BundleID is Rex's application bundle identifier.
const BundleID = "com.superlogical.rex"

const showMainSessionScript = `if application "Rex" is not running then return "not-running"
tell application "Rex"
  set targetSession to missing value
  try
    set currentSession to current session
    if currentSession is not missing value then
      if name of currentSession is not "quick-terminal" then set targetSession to currentSession
    end if
  end try
  if targetSession is missing value then
    repeat with s in sessions
      if name of s is not "quick-terminal" then
        set targetSession to s
        exit repeat
      end if
    end repeat
  end if
  if targetSession is missing value then return "missing"
  activate
  show targetSession
  return "shown"
end tell`

const hideQuickTerminalScript = `if application "Rex" is not running then return "not-running"
tell application "System Events"
  if not (exists process "Rex") then return "not-running"
  set quickVisible to false
  repeat with w in windows of process "Rex"
    if (name of w as text) ends with " - quick-terminal" then
      set quickVisible to true
      exit repeat
    end if
  end repeat
end tell
if not quickVisible then return "not-quick"
tell application "Rex" to perform "client.quick_terminal.toggle"
return "hidden"`

// ShowMainWindow brings a non-quick-terminal Rex session to the front. It
// returns false when Rex is not running or has no main session.
func ShowMainWindow(ctx context.Context, r executil.Runner) bool {
	if r == nil {
		return false
	}
	out, err := r.Run(ctx, "osascript", "-e", showMainSessionScript)
	return err == nil && strings.TrimSpace(string(out)) == "shown"
}

// HideQuickTerminal hides Rex's Quick Terminal when termcast is running inside
// it. It returns true when the window was hidden.
func HideQuickTerminal(ctx context.Context, r executil.Runner) bool {
	if r == nil || os.Getenv("TERM_PROGRAM") != "rex" {
		return false
	}
	out, err := r.Run(ctx, "osascript", "-e", hideQuickTerminalScript)
	return err == nil && strings.TrimSpace(string(out)) == "hidden"
}
