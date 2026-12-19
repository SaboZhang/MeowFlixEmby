package daemon

import (
	"github.com/EasyTidy/MeowFlix/internal/i18n"
	"github.com/EasyTidy/MeowFlix/internal/update"
)

// updateFailureMessage turns a check/install failure into a localized,
// actionable message. The raw error (URL, peer address, transport wording)
// stays in the log; the settings page only shows the friendly text, except
// for unknown failures whose detail is the only clue.
func updateFailureMessage(stage i18n.Key, err error) i18n.Msg {
	detail := ""
	if err != nil {
		detail = err.Error()
	}
	failure, status := update.Classify(err)
	cause := i18n.M(i18n.KeyUpdateErrUnknown, detail)
	switch failure {
	case update.FailureTimeout:
		cause = i18n.M(i18n.KeyUpdateErrTimeout)
	case update.FailureDNS:
		cause = i18n.M(i18n.KeyUpdateErrDNS)
	case update.FailureRefused:
		cause = i18n.M(i18n.KeyUpdateErrRefused)
	case update.FailureNetwork:
		cause = i18n.M(i18n.KeyUpdateErrNetwork)
	case update.FailureTLS:
		cause = i18n.M(i18n.KeyUpdateErrTLS)
	case update.FailureHTTP:
		cause = i18n.M(i18n.KeyUpdateErrHTTP, status)
	case update.FailureChecksum:
		cause = i18n.M(i18n.KeyUpdateErrChecksum)
	case update.FailureSignature:
		cause = i18n.M(i18n.KeyUpdateErrSignature)
	case update.FailureDisk:
		cause = i18n.M(i18n.KeyUpdateErrDisk)
	}
	return i18n.M(stage, cause)
}

// msgError returns an error that writeErr renders in the request language.
func msgError(m i18n.Msg) error { return &i18n.Error{Msg: m} }
