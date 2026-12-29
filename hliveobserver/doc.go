// Package hliveobserver is a live dashboard for a running HLive app. It shows what each session is doing, the Go runtime,
// goroutines, logs, HTTP traffic, and how the program was built.
//
//	logs := hliveobserver.NewLogBuffer(500)
//	l.Logger = slog.New(logs.Wrap(slog.NewJSONHandler(os.Stderr, nil)))
//	l.LoggerDev = slog.New(logs.Wrap(slog.NewTextHandler(os.Stderr, nil)))
//	traffic := hliveobserver.NewTraffic(200)
//
//	home := l.NewPageServer(homePage)
//
//	mux := http.NewServeMux()
//	mux.Handle("/", home)
//	mux.Handle("/debug/hlive/", requireAdmin(hliveobserver.New(ctx, hliveobserver.Config{
//		Sessions: []hliveobserver.Sessions{{Name: "app", Store: home.Sessions}},
//		Logs:     logs,
//		Traffic:  traffic,
//	})))
//	http.ListenAndServe(":3000", traffic.Middleware(mux))
//
// # Security
//
// It shows things that only the people who run your app should see, so put it behind a login, or only listen on an
// address that the public can't reach. Session IDs are never shown. Nothing can be changed unless Config.Actions is set.
package hliveobserver
