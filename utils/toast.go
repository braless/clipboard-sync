package utils

import (
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// toastScriptTemplate 把 toast XML 交给 Windows 运行时显示。
// 第一行占位符是 AppUserModelID，第二行占位符是 toast XML 原文。
// XML 放在单引号 here-string 中，避免 PowerShell 解析 $ 等特殊字符。
const toastScriptTemplate = `[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null
[Windows.UI.Notifications.ToastNotification, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null
[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] | Out-Null

$APP_ID = '%s'

$template = @'
%s
'@

$xml = New-Object Windows.Data.Xml.Dom.XmlDocument
$xml.LoadXml($template)
$toast = New-Object Windows.UI.Notifications.ToastNotification $xml
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier($APP_ID).Show($toast)
`

// PushToastXML 用给定的 toast XML 推送一条通知（支持 appLogoOverride 图标、
// hero 图片预览、动作按钮等完整 ToastGeneric 能力）。
// XML 中若包含双引号需自行处理（这里通过 here-string 传入，无需转义双引号）。
func PushToastXML(appID, xml string) error {
	script := fmt.Sprintf(toastScriptTemplate, appID, xml)

	file := filepath.Join(os.TempDir(), fmt.Sprintf("clipboard-toast-%d.ps1", time.Now().UnixNano()))
	// PowerShell 需要 UTF-8 BOM 才能正确识别中文
	content := append([]byte{0xEF, 0xBB, 0xBF}, []byte(script)...)
	if err := ioutil.WriteFile(file, content, 0600); err != nil {
		return err
	}
	defer os.Remove(file)

	cmd := exec.Command("PowerShell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", file)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}