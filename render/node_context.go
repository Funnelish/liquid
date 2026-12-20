package render

import (
	"github.com/Funnelish/liquid/expressions"
)

// nodeContext provides the evaluation context for rendering the AST.
//
// This type has a clumsy name so that render.Context, in the public API, can
// have a clean name that doesn't stutter.
type nodeContext struct {
	bindings map[string]any
	config   Config
	// iterations counts the render's loop iterations against config.MaxLoopIterations. It is shared by every copy of
	// the context, which is passed by value.
	iterations *int
}

// newNodeContext creates a new evaluation context.
func newNodeContext(scope map[string]any, c Config) nodeContext {
	// The assign tag modifies the scope, so make a copy first.
	// TODO this isn't really the right place for this.
	vars := map[string]any{}
	for k, v := range scope {
		vars[k] = v
	}
	return nodeContext{vars, c, new(int)}
}

// Evaluate evaluates an expression within the template context.
func (c nodeContext) Evaluate(expr expressions.Expression) (out any, err error) {
	return expr.Evaluate(expressions.NewContext(c.bindings, c.config.Config.Config))
}
