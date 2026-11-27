// Package ssh wires the wish SSH servers that host the two TUIs: the client app on one port and the
// admin app on another. SSH is only the transport: nobody is authenticated by SSH, the login screen
// of each app is the real gate, and every session talks to the HTTP API with its own client.
package ssh

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/activeterm"
	wishtea "charm.land/wish/v2/bubbletea"
	"charm.land/wish/v2/logging"
	wishrecover "charm.land/wish/v2/recover"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/admin"
	"github.com/idflxw0/shell-shop-golang/internal/tui/client"
)

const (
	idleTimeout    = 30 * time.Minute
	logoutDeadline = 5 * time.Second
)

// Options says where the servers listen and which API the hosted apps talk to.
type Options struct {
	ClientAddr  string // for example ":2222"
	AdminAddr   string // for example ":2223"
	HostKeyPath string // the key is generated at the first start, then reused so clients do not see it change
	APIURL      string
}

// APIURL turns the address the HTTP API listens on (":8080") into the URL the hosted apps call.
func APIURL(listenAddr string) string {
	host, port, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return "http://" + listenAddr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return "http://" + net.JoinHostPort(host, port)
}

// NewClientServer builds the server that hosts the client app.
func NewClientServer(addr, hostKeyPath, apiURL string) (*ssh.Server, error) {
	return newServer(addr, hostKeyPath, apiURL, func(api *apiclient.Client) tea.Model { return client.New(api) })
}

// NewAdminServer builds the server that hosts the admin app.
func NewAdminServer(addr, hostKeyPath, apiURL string) (*ssh.Server, error) {
	return newServer(addr, hostKeyPath, apiURL, func(api *apiclient.Client) tea.Model { return admin.New(api) })
}

// newServer builds a server that runs one app per session.
func newServer(addr, hostKeyPath, apiURL string, app func(*apiclient.Client) tea.Model) (*ssh.Server, error) {
	return wish.NewServer(
		wish.WithAddress(addr),
		wish.WithHostKeyPath(hostKeyPath),
		wish.WithIdleTimeout(idleTimeout),
		wish.WithMiddleware(perSession(apiURL, app)),
	)
}

// perSession gives every session its own API client, so two people connected at the same time never
// share a login, and revokes that session's token when the app ends, whatever the reason: the user
// quit, the terminal was closed or the connection dropped. Nothing is sent when nobody is logged in.
func perSession(apiURL string, app func(*apiclient.Client) tea.Model) wish.Middleware {
	return func(next ssh.Handler) ssh.Handler {
		return func(sess ssh.Session) {
			api := apiclient.New(apiURL)
			defer logoutIfNeeded(api)

			handler := func(ssh.Session) (tea.Model, []tea.ProgramOption) { return app(api), nil }
			// The first middleware is the innermost: the app runs inside the terminal check, the log and the panic guard.
			wishrecover.Middleware(wishtea.Middleware(handler), activeterm.Middleware(), logging.Middleware())(next)(sess)
		}
	}
}

func logoutIfNeeded(api *apiclient.Client) {
	if api.Token() == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), logoutDeadline)
	defer cancel()
	_ = api.Logout(ctx)
}

// Start opens both ports and serves in the background. A port that cannot be opened is reported at once.
// The returned function stops both servers.
func Start(opts Options) (stop func(), err error) {
	apps := []struct {
		name string
		addr string
		make func(addr, hostKeyPath, apiURL string) (*ssh.Server, error)
	}{
		{"client", opts.ClientAddr, NewClientServer},
		{"admin", opts.AdminAddr, NewAdminServer},
	}

	var started []*ssh.Server
	stop = func() {
		for _, s := range started {
			_ = s.Close()
		}
	}
	for _, app := range apps {
		srv, err := app.make(app.addr, opts.HostKeyPath, opts.APIURL)
		if err != nil {
			stop()
			return nil, fmt.Errorf("ssh %s server: %w", app.name, err)
		}
		listener, err := net.Listen("tcp", app.addr)
		if err != nil {
			stop()
			return nil, fmt.Errorf("ssh %s server: %w", app.name, err)
		}
		started = append(started, srv)
		go func(name string, addr string) {
			if err := srv.Serve(listener); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
				log.Printf("ssh %s server stopped: %v", name, err)
			}
		}(app.name, app.addr)
		log.Printf("ssh %s app listening on %s", app.name, app.addr)
	}
	return stop, nil
}
