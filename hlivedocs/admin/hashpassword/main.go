// Command hashpassword asks for the observer's password, and writes its hash to a file.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"

	"github.com/SamHennessy/hlive/hlivedocs/admin"
)

var errDifferent = errors.New("the passwords aren't the same")

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run() error {
	path := admin.HashFile
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	restore := hideTyping()
	defer restore()

	input := bufio.NewReader(os.Stdin)

	ask := func(prompt string) (string, error) {
		fmt.Fprint(os.Stderr, prompt)

		line, err := input.ReadString('\n')
		fmt.Fprintln(os.Stderr)

		if err != nil {
			return "", fmt.Errorf("read password: %w", err)
		}

		return strings.TrimRight(line, "\r\n"), nil
	}

	password, err := ask(fmt.Sprintf("Observer password (%d characters or more): ", admin.MinPasswordLength))
	if err != nil {
		return err
	}

	again, err := ask("Again: ")
	if err != nil {
		return err
	}

	if password != again {
		return errDifferent
	}

	hash, err := admin.Hash(password)
	if err != nil {
		return fmt.Errorf("hash: %w", err)
	}

	// Removed first, so that an old file's permissions aren't kept
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) { //nolint:gosec // the path is from whoever runs this
		return fmt.Errorf("remove the old file: %w", err)
	}

	if err := os.WriteFile(path, []byte(hash+"\n"), 0o600); err != nil { //nolint:gosec,mnd // as above, and only the owner reads it
		return fmt.Errorf("write the hash: %w", err)
	}

	fmt.Fprintln(os.Stderr, "Wrote", path)

	return nil
}

// hideTyping stops the terminal from showing what's typed, and returns what puts it back. It does nothing if the input
// isn't a terminal.
func hideTyping() func() {
	stty := func(arg string) error {
		cmd := exec.CommandContext(context.Background(), "stty", arg)
		cmd.Stdin = os.Stdin

		return cmd.Run()
	}

	if stty("-echo") != nil {
		return func() {}
	}

	restore := func() { _ = stty("echo") }

	// Ctrl-C mustn't leave the terminal hiding what's typed
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, os.Interrupt)

	go func() {
		<-interrupted
		restore()
		os.Exit(1)
	}()

	return restore
}
