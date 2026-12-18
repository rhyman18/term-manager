package access

import (
	"net"
	"os"
	"os/exec"
	"testing"
)

func TestALoginLinkCountsOnlyThisUsersPrograms(t *testing.T) {
	if os.Getenv("ACCESS_DIAL") != "" {
		conn, err := net.Dial("tcp", os.Getenv("ACCESS_DIAL"))
		if err != nil {
			os.Exit(2)
		}
		buf := make([]byte, 1)
		_, _ = conn.Read(buf)
		os.Exit(0)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	client := exec.Command(os.Args[0], "-test.run=^TestALoginLinkCountsOnlyThisUsersPrograms$")
	client.Env = append(os.Environ(), "ACCESS_DIAL="+listener.Addr().String())
	if err := client.Start(); err != nil {
		t.Fatal(err)
	}
	conn, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		conn.Close()
		_ = client.Wait()
	}()

	server := conn.LocalAddr().String()
	if same, err := sameUser(conn.RemoteAddr().String(), server); err != nil || !same {
		t.Fatalf("sameUser = %v, %v; want true for a program of this user", same, err)
	}
	if same, _ := sameUser("127.0.0.1:1", server); same {
		t.Fatal("sameUser = true for a port no program of this user holds")
	}
	if same, _ := sameUser(conn.RemoteAddr().String(), "127.0.0.1:1"); same {
		t.Fatal("sameUser = true for a connection to another server")
	}
}
