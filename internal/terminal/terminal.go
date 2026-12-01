// Package terminal bridges a browser WebSocket to a shell in a lab workspace pod.
//
// Protocol: binary frames carry terminal bytes in both directions. Text frames
// from the browser are JSON control messages: {"cols":120,"rows":32} resizes.
package terminal

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/remotecommand"
	"k8s.io/streaming/pkg/httpstream"
	"sigs.k8s.io/controller-runtime/pkg/client"

	labsv1alpha1 "github.com/doublekt-corporate/certdaily/api/labs/v1alpha1"
	labscontroller "github.com/doublekt-corporate/certdaily/internal/controller/labs"
	"github.com/doublekt-corporate/certdaily/internal/session"
	"github.com/doublekt-corporate/certdaily/internal/store"
)

// Users finds the user of a session token.
type Users interface {
	SessionUser(ctx context.Context, token string) (store.User, error)
}

type Gateway struct {
	Config        *rest.Config
	Kube          kubernetes.Interface
	Sessions      client.Reader
	LabsNamespace string
	// Users resolves the session cookie to the learner who owns the lab.
	Users   Users
	Cookies session.Cookies
	Log     *slog.Logger
}

func (g *Gateway) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("GET /api/v1/terminal/{session}", g.serve)
	return mux
}

func (g *Gateway) serve(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, err := g.Users.SessionUser(ctx, g.Cookies.Token(r))
	if err != nil {
		http.Error(w, "lab session not found", http.StatusNotFound)
		return
	}
	var ls labsv1alpha1.LabSession
	err = g.Sessions.Get(ctx, client.ObjectKey{Namespace: g.LabsNamespace, Name: r.PathValue("session")}, &ls)
	if err != nil || user.Guest() || ls.Spec.User != user.ID {
		http.Error(w, "lab session not found", http.StatusNotFound)
		return
	}
	if !ls.Status.Phase.Usable() {
		http.Error(w, "lab environment is not ready", http.StatusConflict)
		return
	}

	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow() //nolint:errcheck // best effort once the stream is over

	ctx, cancel := context.WithDeadline(ctx, ls.Status.ExpiresAt.Time)
	defer cancel()

	err = g.attach(ctx, conn, labscontroller.NamespaceFor(&ls))
	switch {
	case err == nil, errors.Is(err, context.Canceled):
		_ = conn.Close(websocket.StatusNormalClosure, "session ended")
	case errors.Is(err, context.DeadlineExceeded):
		_ = conn.Close(websocket.StatusNormalClosure, "lab expired")
	default:
		g.Log.Warn("Terminal stream ended", "session", ls.Name, "err", err)
		_ = conn.Close(websocket.StatusInternalError, "terminal unavailable")
	}
}

type sizeQueue chan remotecommand.TerminalSize

func (q sizeQueue) Next() *remotecommand.TerminalSize {
	s, ok := <-q
	if !ok {
		return nil
	}
	return &s
}

func (g *Gateway) attach(ctx context.Context, conn *websocket.Conn, namespace string) error {
	req := g.Kube.CoreV1().RESTClient().Post().
		Resource("pods").Namespace(namespace).Name(labscontroller.WorkspacePod).SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: labscontroller.WorkspaceName,
			Command:   []string{"bash", "-l"},
			Stdin:     true,
			Stdout:    true,
			TTY:       true,
		}, scheme.ParameterCodec)

	wsExec, err := remotecommand.NewWebSocketExecutor(g.Config, "GET", req.URL().String())
	if err != nil {
		return err
	}
	spdyExec, err := remotecommand.NewSPDYExecutor(g.Config, "POST", req.URL())
	if err != nil {
		return err
	}
	exec, err := remotecommand.NewFallbackExecutor(wsExec, spdyExec, func(err error) bool {
		return httpstream.IsUpgradeFailure(err) || httpstream.IsHTTPSProxyError(err)
	})
	if err != nil {
		return err
	}

	stdinR, stdinW := io.Pipe()
	sizes := make(sizeQueue, 4)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() {
		defer stdinW.Close() //nolint:errcheck // closing a pipe writer never fails
		defer close(sizes)
		for {
			typ, data, err := conn.Read(ctx)
			if err != nil {
				cancel()
				return
			}
			if typ == websocket.MessageBinary {
				if _, err := stdinW.Write(data); err != nil {
					return
				}
				continue
			}
			var msg struct {
				Cols uint16 `json:"cols"`
				Rows uint16 `json:"rows"`
			}
			if json.Unmarshal(data, &msg) == nil && msg.Cols > 0 && msg.Rows > 0 {
				select {
				case sizes <- remotecommand.TerminalSize{Width: msg.Cols, Height: msg.Rows}:
				default:
				}
			}
		}
	}()

	go func() {
		t := time.NewTicker(25 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				_ = conn.Ping(ctx)
			}
		}
	}()

	return exec.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdin:             stdinR,
		Stdout:            &wsWriter{ctx: ctx, conn: conn},
		Tty:               true,
		TerminalSizeQueue: sizes,
	})
}

type wsWriter struct {
	ctx  context.Context
	conn *websocket.Conn
}

func (w *wsWriter) Write(p []byte) (int, error) {
	if err := w.conn.Write(w.ctx, websocket.MessageBinary, p); err != nil {
		return 0, err
	}
	return len(p), nil
}
