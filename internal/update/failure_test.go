package update

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"syscall"
	"testing"
)

func TestClassify(t *testing.T) {
	wrap := func(err error) error {
		return &url.Error{Op: "Get", URL: "https://github.com/o/r/releases/download/v1/x.zip", Err: err}
	}
	cases := []struct {
		name       string
		err        error
		want       Failure
		wantStatus int
	}{
		{"deadline", wrap(context.DeadlineExceeded), FailureTimeout, 0},
		{"net timeout", wrap(&net.OpError{Op: "dial", Err: timeoutErr{}}), FailureTimeout, 0},
		{"dns", wrap(&net.OpError{Op: "dial", Err: &net.DNSError{Err: "no such host", Name: "github.com"}}), FailureDNS, 0},
		{"refused", wrap(&net.OpError{Op: "dial", Err: os.NewSyscallError("connect", syscall.ECONNREFUSED)}), FailureRefused, 0},
		{"reset", wrap(&net.OpError{Op: "read", Err: os.NewSyscallError("read", syscall.ECONNRESET)}), FailureNetwork, 0},
		{"eof", wrap(io.ErrUnexpectedEOF), FailureNetwork, 0},
		{"tls", wrap(x509.UnknownAuthorityError{}), FailureTLS, 0},
		{"http", newHTTPStatusError("update: download https://example.test/x.zip: 404 Not Found", 404), FailureHTTP, 404},
		{"checksum", fmt.Errorf("update: %w for x.zip (got a, want b)", ErrChecksum), FailureChecksum, 0},
		{"signature", fmt.Errorf("update: signature of %s does not match: %w", ChecksumsAsset, ErrSignature), FailureSignature, 0},
		{"disk", &os.PathError{Op: "write", Path: "C:\\tmp\\x", Err: syscall.ENOSPC}, FailureDisk, 0},
		{"unknown", errors.New("something odd"), FailureUnknown, 0},
	}
	for _, c := range cases {
		got, status := Classify(c.err)
		if got != c.want || status != c.wantStatus {
			t.Errorf("%s: Classify = %q,%d want %q,%d", c.name, got, status, c.want, c.wantStatus)
		}
	}
	if f, _ := Classify(nil); f != "" {
		t.Errorf("Classify(nil) = %q, want empty", f)
	}
}

type timeoutErr struct{}

func (timeoutErr) Error() string   { return "i/o timeout" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }
