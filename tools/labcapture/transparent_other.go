//go:build !linux

package main

import (
	"fmt"
	"runtime"
)

// platformTransparent refuses the flag: the transparent dial is Linux only
// (design 6.7, 12).
func platformTransparent() (transparentOptions, optionSetter, error) {
	return transparentOptions{}, nil, fmt.Errorf("-transparent is not supported on %s: it sets IP_TRANSPARENT, "+
		"a Linux socket option; run labcapture on Linux, or drop -transparent for a plain forwarder", runtime.GOOS)
}
