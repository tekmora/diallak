//go:build semgrep_fixture

package fixture

import (
	"context"
	"net"
	"testing"
)

func freesThePortItReturns(t *testing.T) string {
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	// ruleid: no-freed-port-reuse
	if closeErr := ln.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	return addr
}

func freesThePortNumber() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	// ruleid: no-freed-port-reuse
	_ = ln.Close()
	return port, nil
}

func assignsToAnExistingVariable() (addr string, err error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	addr = ln.Addr().String()
	// ruleid: no-freed-port-reuse
	return addr, ln.Close()
}

func holdsThePortUntilCleanup(t *testing.T) (string, net.Listener) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	t.Cleanup(func() {
		// ok: no-freed-port-reuse
		_ = ln.Close()
	})
	return addr, ln
}

func holdsThePortUntilReturn(use func(string) error) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	addr := ln.Addr().String()
	// ok: no-freed-port-reuse
	defer ln.Close()
	return use(addr)
}

func closesWithoutReadingTheAddress() error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	// ok: no-freed-port-reuse
	return ln.Close()
}
