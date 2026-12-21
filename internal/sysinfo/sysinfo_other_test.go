//go:build !linux

package sysinfo

import (
	"errors"
	"strings"
	"testing"
)

func TestStubsReportNotSupported(t *testing.T) {
	r := OS()
	errs := map[string]error{}
	_, errs["fd"] = r.FdLimit()
	_, errs["port"] = r.PortRange()
	_, errs["pipe"] = r.Pipe()
	_, errs["somaxconn"] = r.Somaxconn()
	for name, err := range errs {
		if !errors.Is(err, errors.ErrUnsupported) || !strings.Contains(err.Error(), "not supported") {
			t.Errorf("%s: error = %v, want one that wraps ErrUnsupported and says so", name, err)
		}
	}
}
