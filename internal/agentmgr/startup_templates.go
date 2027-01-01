package agentmgr

import (
	"fmt"
	"html"
	"strings"
)

const launchAgentLabel = "com.prodtag.agent"

func MacLaunchAgentPlist(agentPath string) string {
	path := html.EscapeString(agentPath)
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>` + launchAgentLabel + `</string>
  <key>ProgramArguments</key><array><string>` + path + `</string><string>run</string></array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><dict><key>SuccessfulExit</key><false/></dict>
  <key>LimitLoadToSessionType</key><string>Aqua</string>
</dict></plist>
`
}

func LinuxAutostartDesktop(agentPath string) string {
	escaped := strings.ReplaceAll(agentPath, `"`, `\"`)
	return fmt.Sprintf("[Desktop Entry]\nType=Application\nName=ProdTag Agent\nComment=Keep ProdTag terminal sounds active\nExec=\"%s\" run\nTerminal=false\nX-GNOME-Autostart-enabled=true\n", escaped)
}

func WindowsRunValue(agentPath string) string { return `"` + agentPath + `" run` }
