package main

import "golang.org/x/sys/unix"

// platformTransparent returns the Linux option numbers and setsockopt
// (design 6.7: the constants come from golang.org/x/sys/unix, because
// package syscall lacks IP_BIND_ADDRESS_NO_PORT and IPV6_TRANSPARENT).
func platformTransparent() (transparentOptions, optionSetter, error) {
	return transparentOptions{
		LevelIP:         unix.IPPROTO_IP,
		LevelIPv6:       unix.IPPROTO_IPV6,
		IPTransparent:   unix.IP_TRANSPARENT,
		IPv6Transparent: unix.IPV6_TRANSPARENT,
		BindNoPort:      unix.IP_BIND_ADDRESS_NO_PORT,
	}, setsockoptInt, nil
}

func setsockoptInt(fd uintptr, level, name, value int) error {
	return unix.SetsockoptInt(int(fd), level, name, value) // #nosec G115 -- a descriptor fits an int
}
