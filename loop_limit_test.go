package liquid

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func renderWithLimit(t *testing.T, limit int, source string) string {
	t.Helper()

	engine := NewEngine()
	engine.SetMaxLoopIterations(limit)
	out, err := engine.ParseAndRenderString(source, emptyBindings)
	require.NoError(t, err)

	return out
}

func TestLoopsHaveNoLimitByDefault(t *testing.T) {
	out, err := NewEngine().ParseAndRenderString(`{% for i in (1..2000) %}x{% endfor %}`, emptyBindings)
	require.NoError(t, err)
	require.Equal(t, 2000, strings.Count(out, "x"))
}

// A range of two billion must stop at the budget, not run for minutes.
func TestLoopLimitStopsAHugeRange(t *testing.T) {
	started := time.Now()
	out := renderWithLimit(t, 1000, `a{% for i in (1..2000000000) %}x{% endfor %}b`)

	require.Less(t, time.Since(started), 2*time.Second)
	require.Equal(t, 1000, strings.Count(out, "x"))
	require.Contains(t, out, "liquid-error")
	require.Contains(t, out, "more than 1000 iterations")
}

func TestLoopLimitCountsNestedLoopsTogether(t *testing.T) {
	nested := `{% for a in (1..%d) %}{% for b in (1..%d) %}x{% endfor %}{% endfor %}`
	within := renderWithLimit(t, 100, strings.NewReplacer("%d", "5").Replace(nested))
	require.Equal(t, 25, strings.Count(within, "x"))
	require.NotContains(t, within, "liquid-error")

	// 20 outer + 400 inner iterations
	past := renderWithLimit(t, 100, strings.NewReplacer("%d", "20").Replace(nested))
	require.Contains(t, past, "liquid-error")
	require.Less(t, strings.Count(past, "x"), 400)
}

func TestLoopLimitCountsTablerows(t *testing.T) {
	out := renderWithLimit(t, 10, `{% tablerow i in (1..1000000) cols:2 %}x{% endtablerow %}`)
	require.Contains(t, out, "liquid-error")
}

// The budget is one render's: the same engine renders the same template again with a fresh one.
func TestLoopLimitIsPerRender(t *testing.T) {
	engine := NewEngine()
	engine.SetMaxLoopIterations(10)
	template, err := engine.ParseString(`{% for i in (1..8) %}x{% endfor %}`)
	require.Nil(t, err)

	for range 3 {
		out, renderErr := template.RenderString(emptyBindings)
		require.Nil(t, renderErr)
		require.Equal(t, "xxxxxxxx", out)
	}
}

func renderWithOutputLimit(t *testing.T, limit int, source string) string {
	t.Helper()

	engine := NewEngine()
	engine.SetMaxOutputBytes(limit)
	out, err := engine.ParseAndRenderString(source, emptyBindings)
	require.NoError(t, err)

	return out
}

// Doubling a string with append is 26 iterations to half a gigabyte: the loop budget can't see it.
func TestOutputLimitStopsADoublingString(t *testing.T) {
	started := time.Now()
	out := renderWithOutputLimit(t, 1<<20, `{% assign a = "xxxxxxxx" %}{% for i in (1..40) %}{% assign a = a | append: a %}{% endfor %}{{ a | size }}`)

	require.Less(t, time.Since(started), 2*time.Second)
	require.Contains(t, out, "liquid-error")
	require.Contains(t, out, "larger than 1048576 bytes")
}

func TestOutputLimitStopsACapturedDoubling(t *testing.T) {
	out := renderWithOutputLimit(t, 1<<20,
		`{% assign a = "xxxxxxxx" %}{% for i in (1..40) %}{% capture a %}{{ a }}{{ a }}{% endcapture %}{% endfor %}{{ a | size }}`)
	require.Contains(t, out, "liquid-error")
	require.Contains(t, out, "larger than 1048576 bytes")
}

// A short string printed many times is the other way to a large page.
func TestOutputLimitStopsAnEndlessPage(t *testing.T) {
	out := renderWithOutputLimit(t, 10_000, `{% for i in (1..1000000) %}0123456789{% endfor %}`)
	require.LessOrEqual(t, len(out), 10_000+300)
	require.Contains(t, out, "liquid-error")
	require.Contains(t, out, "larger than 10000 bytes")
}

func TestOutputLimitLeavesAPageUnderItAlone(t *testing.T) {
	out := renderWithOutputLimit(t, 1000, `{% assign a = "hello" %}{% capture b %}{{ a }} {{ a }}{% endcapture %}<p>{{ b }}</p>`)
	require.Equal(t, "<p>hello hello</p>", out)
}

func TestOutputLimitIsOffByDefault(t *testing.T) {
	out, err := NewEngine().ParseAndRenderString(`{% assign a = "x" %}{% for i in (1..20) %}{% assign a = a | append: a %}{% endfor %}{{ a | size }}`, emptyBindings)
	require.NoError(t, err)
	require.Equal(t, "1048576", out)
}
