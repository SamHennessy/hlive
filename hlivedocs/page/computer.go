package page

import (
	"context"
	"crypto/rand"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivedocs/sessions"
)

// The quick start guides have some commands and notes that depend on the computer that the reader works on. The reader's
// choice is kept in a session, like the Session example does: a cookie has the session's ID, and the server's memory has
// the choice.

const (
	computerMac     = "mac"
	computerWindows = "windows"
	computerLinux   = "linux"
	// computerAll shows what's for every computer, with labels. It doesn't need HLive, so it's also for a page that's static.
	computerAll = "all"
)

var computerOptions = []struct{ value, label string }{
	{computerMac, "Mac"}, {computerWindows, "Windows"}, {computerLinux, "Linux"}, {computerAll, "Show all"},
}

const computerCookie = "hlivedocs_session"

// maxComputerSessions limits the memory that's used, as anyone can start a session.
const maxComputerSessions = 10_000

var computers = &computerStore{choice: map[string]string{}}

type computerStore struct {
	mu     sync.Mutex
	choice map[string]string
	order  []string
}

func (s *computerStore) set(sessionID, computer string) {
	if sessionID == "" {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.choice[sessionID]; !exists {
		s.order = append(s.order, sessionID)

		if len(s.order) > maxComputerSessions {
			delete(s.choice, s.order[0])
			s.order = s.order[1:]
		}
	}

	s.choice[sessionID] = computer
}

func (s *computerStore) get(sessionID string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.choice[sessionID]
}

type computerCtxKey string

const (
	computerSessionKey  computerCtxKey = "session"
	computerDetectedKey computerCtxKey = "detected"
)

// QuickStart is a quick start guide, for code outside this package, which can't name the guide's type.
type QuickStart struct {
	// Handler serves the guide, see Guide
	Handler func() http.Handler
	// Static is the guide showing what's for every computer, with labels, for reading its content without a visitor
	Static func() *l.Page
}

func NewQuickStart(guide func(c *computerChoice) *l.Page) QuickStart {
	return QuickStart{
		Handler: func() http.Handler { return Guide(guide) },
		Static:  func() *l.Page { return guide(newComputerChoice(computerAll)) },
	}
}

// Guide serves a quick start guide. It gives each visitor a session, to keep their choice of computer in.
//
// Like in the Session example, the choice is read when a component is mounted, which is when the page connects. The guide is
// also told the choice for the first load, so that people don't see another computer's commands until then.
func Guide(guide func(c *computerChoice) *l.Page) http.Handler {
	server := l.NewPageServerWithSessionStore(NewQuickStart(guide).Static, sessions.Docs)

	return computerSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// HLive's own requests, to connect
		if r.URL.Query().Has("hlive") {
			server.ServeHTTP(w, r)

			return
		}

		guide(newComputerChoice(chosenComputer(r.Context()))).ServeHTTP(w, r)
	}))
}

func computerSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var sessionID string

		if cookie, err := r.Cookie(computerCookie); err == nil {
			sessionID = cookie.Value
		} else {
			sessionID = rand.Text()

			// Lax, so that someone who follows a link to a guide keeps their choice
			http.SetCookie(w, &http.Cookie{
				Name: computerCookie, Value: sessionID, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode,
			})
		}

		ctx := context.WithValue(r.Context(), computerSessionKey, sessionID)
		ctx = context.WithValue(ctx, computerDetectedKey, detectComputer(r.UserAgent()))

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// detectComputer is the best guess for someone who hasn't chosen.
func detectComputer(userAgent string) string {
	switch {
	case strings.Contains(userAgent, "Windows"):
		return computerWindows
	// An Android phone says that it's Linux too
	case strings.Contains(userAgent, "Linux") && !strings.Contains(userAgent, "Android"):
		return computerLinux
	default:
		return computerMac
	}
}

func chosenComputer(ctx context.Context) string {
	sessionID, _ := ctx.Value(computerSessionKey).(string)
	if computer := computers.get(sessionID); computer != "" {
		return computer
	}

	if detected, ok := ctx.Value(computerDetectedKey).(string); ok {
		return detected
	}

	return computerMac
}

// computerChoice is one page's choice of computer. The page can have many pickers, and they all show the same choice.
type computerChoice struct {
	// guide has the choice in an attribute, and the stylesheet hides what's for other computers
	guide   *l.Tag
	current string
	buttons map[string][]*l.Component
}

func newComputerChoice(computer string) *computerChoice {
	c := &computerChoice{guide: l.T("div"), buttons: map[string][]*l.Component{}}
	c.show(computer)

	return c
}

func (c *computerChoice) show(computer string) {
	c.current = computer
	c.guide.Add(l.Attrs{"data-computer": computer})

	for value, buttons := range c.buttons {
		for _, button := range buttons {
			button.Add(l.Attrs{"aria-pressed": strconv.FormatBool(value == computer)})
		}
	}
}

func (c *computerChoice) picker() *l.Tag {
	group := l.T("div", l.Class("computer-picker"), l.Attrs{"role": "group", "aria-label": "Your computer"},
		l.T("span", "Your computer:"),
	)

	for _, option := range computerOptions {
		button := l.C("button",
			l.Attrs{"type": "button", "aria-pressed": strconv.FormatBool(option.value == c.current)}, option.label,
			l.On("click", func(ctx context.Context, _ l.Event) {
				sessionID, _ := ctx.Value(computerSessionKey).(string)
				computers.set(sessionID, option.value)
				c.show(option.value)
			}),
		)
		c.buttons[option.value] = append(c.buttons[option.value], button)
		group.Add(button)
	}

	return group
}

// steps is for commands that depend on the computer. It has a picker, and then what's for each computer, from onComputer.
func (c *computerChoice) steps(versions ...any) *l.Tag {
	return l.T("div", append([]any{l.Class("computer-steps"), c.picker()}, versions...)...)
}

// guidePage is DocPage for a guide that's served with Guide.
func guidePage(c *computerChoice, p *l.Page, title, crumbLabel, activeHref, description string, sections ...any) {
	c.guide.Add(sections...)

	// The attribute isn't on the component that's mounted, as the first render has already read the component's own
	root := l.CM("div", c.guide)
	root.SetMount(func(ctx context.Context) {
		c.show(chosenComputer(ctx))
	})

	DocPage(p, title, crumbLabel, activeHref, description, root)
}

// onComputer only shows its content to people who have one of these computers, separated by spaces. The label is for when
// they're all shown.
func onComputer(which string, content ...any) *l.Tag {
	var names []string

	for _, option := range computerOptions {
		if slices.Contains(strings.Fields(which), option.value) {
			names = append(names, option.label)
		}
	}

	return l.T("div", append([]any{
		l.Attrs{"data-for": which},
		l.T("p", l.Class("computer-label"), "On "+strings.Join(names, " or ")),
	}, content...)...)
}

// moduleStep has the commands that start a guide's project.
func moduleStep(c *computerChoice) *l.Tag {
	return projectStep(c, "tips/assets")
}

// projectStep is moduleStep for a project that needs other folders.
func projectStep(c *computerChoice, folders ...string) *l.Tag {
	const inModule = `
cd tips
go mod init example.com/tips`

	return c.steps(
		onComputer("mac linux", highlightBlock("shell", "mkdir -p "+strings.Join(folders, " ")+inModule)),
		onComputer("windows", highlightBlock("shell", "mkdir "+strings.Join(folders, ", ")+inModule)),
	)
}
