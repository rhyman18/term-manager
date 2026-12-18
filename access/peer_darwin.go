package access

import (
	"bufio"
	"bytes"
	"errors"
	"net"
	"os"
	"os/exec"
	"strconv"
)

// NOTE: lsof run as this user sees only this user's sockets, and -p ^pid
// leaves out the server's own end. Only a socket whose name is exactly this
// connection, client to server, counts.
func sameUser(client, server string) (bool, error) {
	host, port, err := net.SplitHostPort(client)
	if err != nil {
		return false, err
	}

	out, err := exec.Command("/usr/sbin/lsof", "-nP", "-a", "-Fn", "-sTCP:ESTABLISHED",
		"-u", strconv.Itoa(os.Getuid()), "-p", "^"+strconv.Itoa(os.Getpid()),
		"-iTCP@"+net.JoinHostPort(host, port)).Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	want := "n" + client + "->" + server
	lines := bufio.NewScanner(bytes.NewReader(out))
	for lines.Scan() {
		if lines.Text() == want {
			return true, nil
		}
	}

	return false, nil
}

// NOTE: another user can listen on the port while Term Manager is down; the
// browser must not be sent there with a login link and the session cookie.
func OwnListener(addr string) (bool, error) {
	out, err := exec.Command("/usr/sbin/lsof", "-nP", "-a", "-t", "-sTCP:LISTEN",
		"-u", strconv.Itoa(os.Getuid()), "-iTCP@"+addr).Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return false, nil
	}

	return err == nil && len(bytes.TrimSpace(out)) > 0, err
}

func isWSL() bool { return false }
