package access

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"net/netip"
	"os"
	"strconv"
	"strings"
)

// NOTE: /proc/net/tcp lists the owner of every local TCP socket. The client
// end of this exact connection (both addresses and ports, established) tells
// whose program sent the request. Under WSL a request from the Windows browser
// arrives through a relay owned by root, or from outside the distro.
func sameUser(client, server string) (bool, error) {
	from, err := netip.ParseAddrPort(client)
	if err != nil {
		return false, err
	}
	to, err := netip.ParseAddrPort(server)
	if err != nil {
		return false, err
	}

	for _, table := range []struct {
		path string
		v6   bool
	}{{"/proc/net/tcp", false}, {"/proc/net/tcp6", true}} {
		if !table.v6 && (!from.Addr().Unmap().Is4() || !to.Addr().Unmap().Is4()) {
			continue
		}
		content, err := os.ReadFile(table.path)
		if err != nil {
			continue
		}
		if uid, found := socketOwner(content, procAddr(from, table.v6), procAddr(to, table.v6)); found {
			return uid == os.Getuid() || (isWSL() && uid == 0), nil
		}
	}
	if isWSL() {
		return true, nil
	}

	return false, fmt.Errorf("no socket from %s to %s", client, server)
}

// NOTE: another user can listen on the port while Term Manager is down; the
// browser must not be sent there with a login link and the session cookie.
func OwnListener(addr string) (bool, error) {
	listen, err := netip.ParseAddrPort(addr)
	if err != nil {
		return false, err
	}
	for _, table := range []struct {
		path, anywhere string
		v6             bool
	}{{"/proc/net/tcp", "00000000:0000", false}, {"/proc/net/tcp6", "00000000000000000000000000000000:0000", true}} {
		if !table.v6 && !listen.Addr().Unmap().Is4() {
			continue
		}
		content, err := os.ReadFile(table.path)
		if err != nil {
			continue
		}
		if uid, found := socketOwnerIn(content, procAddr(listen, table.v6), table.anywhere, "0A"); found {
			return uid == os.Getuid(), nil
		}
	}

	return false, nil
}

func procAddr(addr netip.AddrPort, v6 bool) string {
	var raw []byte
	if v6 {
		ip := addr.Addr().As16()
		raw = ip[:]
	} else {
		ip := addr.Addr().Unmap().As4()
		raw = ip[:]
	}

	var hex strings.Builder
	for word := 0; word < len(raw); word += 4 {
		fmt.Fprintf(&hex, "%08X", binary.NativeEndian.Uint32(raw[word:word+4]))
	}

	return fmt.Sprintf("%s:%04X", hex.String(), addr.Port())
}

func socketOwner(table []byte, local, remote string) (int, bool) {
	return socketOwnerIn(table, local, remote, "01")
}

func socketOwnerIn(table []byte, local, remote, state string) (int, bool) {
	lines := bufio.NewScanner(bytes.NewReader(table))
	for lines.Scan() {
		fields := strings.Fields(lines.Text())
		if len(fields) < 8 || fields[1] != local || fields[2] != remote || fields[3] != state {
			continue
		}
		uid, err := strconv.Atoi(fields[7])
		if err != nil {
			return 0, false
		}

		return uid, true
	}

	return 0, false
}

func isWSL() bool {
	version, err := os.ReadFile("/proc/version")

	return err == nil && bytes.Contains(bytes.ToLower(version), []byte("microsoft"))
}
