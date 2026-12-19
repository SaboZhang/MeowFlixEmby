package daemon

import (
	"net"
	"net/url"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/EasyTidy/MeowFlix/internal/i18n"
)

func TestUpdateFailureMessageIsFriendly(t *testing.T) {
	// The raw error the user used to see: a URL, the peer address and the Go
	// transport wording, all in English.
	raw := &url.Error{
		Op:  "Get",
		URL: "https://github.com/EasyTidy/MeowFlix/releases/download/v1.8.0.20261219/meowflix_v1.8.0.20261219_windows_amd64.zip",
		Err: &net.OpError{Op: "read", Err: os.NewSyscallError("read", syscall.ECONNRESET)},
	}
	msg := updateFailureMessage(i18n.KeyUpdateInstallFailed, raw)

	zh := msg.In(i18n.ZH)
	for _, want := range []string{"安装更新失败", "网络连接中断"} {
		if !strings.Contains(zh, want) {
			t.Errorf("zh message %q missing %q", zh, want)
		}
	}
	for _, leak := range []string{"https://", "tcp", "update: download"} {
		if strings.Contains(zh, leak) {
			t.Errorf("zh message %q leaks raw detail %q", zh, leak)
		}
	}

	en := msg.In(i18n.EN)
	for _, want := range []string{"Update install failed", "network connection"} {
		if !strings.Contains(en, want) {
			t.Errorf("en message %q missing %q", en, want)
		}
	}
	if strings.Contains(en, "https://") || strings.Contains(en, "tcp") {
		t.Errorf("en message %q leaks raw detail", en)
	}
}

func TestUpdateFailureMessageStagesAndDetails(t *testing.T) {
	check := updateFailureMessage(i18n.KeyUpdateCheckFailed, &url.Error{
		Op: "Get", URL: "https://api.github.com/x", Err: timeoutErr{},
	}).In(i18n.ZH)
	if !strings.Contains(check, "检查更新失败") || !strings.Contains(check, "超时") {
		t.Errorf("check timeout message = %q", check)
	}

	unknown := updateFailureMessage(i18n.KeyUpdateInstallFailed, errPlain("disk is on fire")).In(i18n.ZH)
	if !strings.Contains(unknown, "安装更新失败") || !strings.Contains(unknown, "disk is on fire") {
		t.Errorf("unknown message should keep the detail, got %q", unknown)
	}
}

type timeoutErr struct{}

func (timeoutErr) Error() string   { return "i/o timeout" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }

type errPlain string

func (e errPlain) Error() string { return string(e) }
