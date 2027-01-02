package session

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// ErrFindings reports that a command printed findings.
var ErrFindings = errors.New("findings")

// PrintFindings sorts and prints findings. It returns ErrFindings if there are any.
func PrintFindings(output io.Writer, findings []plugin.Finding) error {
	slices.SortStableFunc(findings, func(a, b plugin.Finding) int {
		return cmp.Or(cmp.Compare(a.Position.Filename, b.Position.Filename), cmp.Compare(a.Position.Line, b.Position.Line), cmp.Compare(a.Position.Column, b.Position.Column), cmp.Compare(a.Rule, b.Rule), cmp.Compare(a.Message, b.Message))
	})
	for _, finding := range findings {
		fmt.Fprintln(output, finding)
	}
	if len(findings) > 0 {
		return ErrFindings
	}
	return nil
}
