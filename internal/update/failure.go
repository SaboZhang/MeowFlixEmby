package update

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"os"
	"syscall"
)

// Failure is a coarse reason a check or install failed. The daemon maps it to
// a localized, actionable message instead of showing the raw Go error (which
// carries the download URL, peer address and transport wording).
type Failure string

const (
	FailureTimeout   Failure = "timeout"
	FailureDNS       Failure = "dns"
	FailureRefused   Failure = "refused"
	FailureNetwork   Failure = "network"
	FailureTLS       Failure = "tls"
	FailureHTTP      Failure = "http"
	FailureChecksum  Failure = "checksum"
	FailureSignature Failure = "signature"
	FailureDisk      Failure = "disk"
	FailureUnknown   Failure = "unknown"
)

// ErrChecksum reports a downloaded archive whose SHA-256 does not match the
// release's SHA256SUMS.txt.
var ErrChecksum = errors.New("checksum mismatch")

// ErrSignature reports a release signature that is missing, malformed or does
// not match the checksum file.
var ErrSignature = errors.New("signature verification failed")

// httpStatusError is a non-200 response while checking or fetching a release.
// The message is the historical text so logs and tests stay unchanged.
type httpStatusError struct {
	msg  string
	code int
}

func (e *httpStatusError) Error() string { return e.msg }

func newHTTPStatusError(msg string, code int) error {
	return &httpStatusError{msg: msg, code: code}
}

// Classify inspects an error returned by Check or Install. For FailureHTTP the
// response status code is returned as well.
func Classify(err error) (Failure, int) {
	if err == nil {
		return "", 0
	}
	var status *httpStatusError
	if errors.As(err, &status) {
		return FailureHTTP, status.code
	}
	if errors.Is(err, ErrChecksum) {
		return FailureChecksum, 0
	}
	if errors.Is(err, ErrSignature) {
		return FailureSignature, 0
	}
	// Local write errors: *os.PathError only wraps file paths (network
	// syscalls come through *os.SyscallError, so a reset is not mistaken for
	// a disk failure).
	var pathErr *os.PathError
	var linkErr *os.LinkError
	if errors.As(err, &pathErr) || errors.As(err, &linkErr) ||
		errors.Is(err, syscall.ENOSPC) || errors.Is(err, syscall.EACCES) ||
		errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EROFS) {
		return FailureDisk, 0
	}
	var certErr *tls.CertificateVerificationError
	var unknownAuth x509.UnknownAuthorityError
	var certInvalid x509.CertificateInvalidError
	var hostErr x509.HostnameError
	var sysRoots x509.SystemRootsError
	var recordErr tls.RecordHeaderError
	if errors.As(err, &certErr) || errors.As(err, &unknownAuth) ||
		errors.As(err, &certInvalid) || errors.As(err, &hostErr) ||
		errors.As(err, &sysRoots) || errors.As(err, &recordErr) {
		return FailureTLS, 0
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, os.ErrDeadlineExceeded) {
		return FailureTimeout, 0
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		if dnsErr.Timeout() || dnsErr.Temporary() {
			return FailureTimeout, 0
		}
		return FailureDNS, 0
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return FailureTimeout, 0
	}
	if isConnectionRefused(err) {
		return FailureRefused, 0
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, syscall.ENETUNREACH) || errors.Is(err, syscall.EHOSTUNREACH) ||
		isConnectionReset(err) {
		return FailureNetwork, 0
	}
	if errors.As(err, &netErr) {
		return FailureNetwork, 0
	}
	return FailureUnknown, 0
}
