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

func holdsThePortUntilTheDeferredClose(use func(string) error) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	addr := ln.Addr().String()
	defer func() {
		// ok: no-freed-port-reuse
		_ = ln.Close()
	}()
	return use(addr)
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

func freesThePortInASubtest(t *testing.T, use func(string) error) {
	t.Run("subtest", func(t *testing.T) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		addr := ln.Addr().String()
		// ruleid: no-freed-port-reuse
		if err = ln.Close(); err != nil {
			t.Fatal(err)
		}
		if err = use(addr); err != nil {
			t.Fatal(err)
		}
	})
}

func freesThePortBeforeTheCall(use func(string) error) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	addr := ln.Addr().String()
	// ruleid: no-freed-port-reuse
	closeErr := ln.Close()
	if closeErr != nil {
		return closeErr
	}
	return use(addr)
}

func dropsTheCloseError(use func(string) error) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	addr := ln.Addr().String()
	// ruleid: no-freed-port-reuse
	ln.Close()
	return use(addr)
}

func closesAfterTheLastUse(use func(string) error) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	addr := ln.Addr().String()
	if err = use(addr); err != nil {
		return err
	}
	// ok: no-freed-port-reuse
	return ln.Close()
}

func closesOnAnErrorBranch(use func(string) error) (net.Listener, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	addr := ln.Addr().String()
	if err = use(addr); err != nil {
		// ok: no-freed-port-reuse
		_ = ln.Close()
		return nil, err
	}
	return ln, nil
}

func holdsThePortInASubtest(t *testing.T, use func(string) error) {
	t.Run("subtest", func(t *testing.T) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		addr := ln.Addr().String()
		t.Cleanup(func() {
			// ok: no-freed-port-reuse
			_ = ln.Close()
		})
		if err = use(addr); err != nil {
			t.Fatal(err)
		}
	})
}
