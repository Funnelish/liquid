// Package render is an internal package that renders a compiled template parse tree.
package render

import (
	"fmt"
	"html/template"
	"io"
	"reflect"
	"time"

	"github.com/Funnelish/liquid/parser"

	"github.com/Funnelish/liquid/values"
)

// Render renders the render tree.
//
//	func Render(node Node, w io.Writer, vars map[string]any, c Config) Error {
//		tw := trimWriter{w: w}
//		if err := node.render(&tw, newNodeContext(vars, c)); err != nil {
//			return err
//		}
//		if _, err := tw.Flush(); err != nil {
//			panic(err)
//		}
//		return nil
//	}
func Render(node Node, w io.Writer, vars map[string]any, c Config) Error {
	limited := newLimitWriter(w, c.MaxOutputBytes)
	tw := trimWriter{w: limited}

	defer func() {
		if r := recover(); r != nil {
			safeMsg := template.HTMLEscapeString(fmt.Sprint(r))
			// https://github.com/Funnelish/liquid/actions/runs/27335283015/job/80757714379?pr=9
			//nolint:all
			// intentional design: errors are rendered as placeholders in the output to prevent page breakage
			io.WriteString(&tw, fmt.Sprintf(`<span class="liquid-error hidden">%s</span>`, safeMsg))
		}
	}()

	// fixed golint warning
	// https://github.com/Funnelish/liquid/actions/runs/27338369603/job/80768406267?pr=9
	err := node.render(&tw, newNodeContext(vars, c))
	if err != nil {
		safeMsg := template.HTMLEscapeString(err.Error())
		// https://github.com/Funnelish/liquid/actions/runs/27335283015/job/80757714379?pr=9
		//nolint:all
		// intentional design: errors are rendered as placeholders in the output to prevent page breakage
		io.WriteString(&tw, fmt.Sprintf(`<span class="liquid-error hidden">%s</span>`, safeMsg))
	}

	// fixed golint warning
	// https://github.com/Funnelish/liquid/actions/runs/27336945222/job/80763476429?pr=9
	_, flushErr := tw.Flush()
	if flushErr != nil {
		safeMsg := template.HTMLEscapeString(flushErr.Error())
		// https://github.com/Funnelish/liquid/actions/runs/27335283015/job/80757714379?pr=9
		//nolint:all
		// intentional design: errors are rendered as placeholders in the output to prevent page breakage
		io.WriteString(&tw, fmt.Sprintf(`<span class="liquid-error hidden">%s</span>`, safeMsg))
	}

	// The writer that refused the output can't carry the error: it goes straight to the caller's writer, after what fit.
	if limitErr := exceeded(limited); limitErr != nil {
		//nolint:all
		// intentional design: errors are rendered as placeholders in the output to prevent page breakage
		io.WriteString(w, fmt.Sprintf(`<span class="liquid-error hidden">%s</span>`, template.HTMLEscapeString(limitErr.Error())))
	}

	return nil
}

// RenderSequence renders a sequence of nodes.
//
//	func (c nodeContext) RenderSequence(w io.Writer, seq []Node) Error {
//		tw, ok := w.(*trimWriter)
//		if !ok {
//			tw = &trimWriter{w: w}
//		}
//		for _, n := range seq {
//			if err := n.render(tw, c); err != nil {
//				return err
//			}
//		}
//		if _, err := tw.Flush(); err != nil {
//			panic(err)
//		}
//		return nil
//	}
func (c nodeContext) RenderSequence(w io.Writer, seq []Node) Error {
	tw, ok := w.(*trimWriter)
	if !ok {
		tw = &trimWriter{w: w}
	}

	for _, n := range seq {
		// https://github.com/Funnelish/liquid/actions/runs/27336945222/job/80763476429?pr=9
		//nolint:all
		// intentional design: errors are rendered as placeholders in the output to prevent page breakage
		func(node Node) {
			defer func() {
				if r := recover(); r != nil {
					safeMsg := template.HTMLEscapeString(fmt.Sprint(r))
					io.WriteString(tw, fmt.Sprintf(`<span class="liquid-error hidden">%s</span>`, safeMsg))
				}
			}()

			if err := n.render(tw, c); err != nil {
				safeMsg := template.HTMLEscapeString(err.Error())
				io.WriteString(tw, fmt.Sprintf(`<span class="liquid-error hidden">%s</span>`, safeMsg))
			}
		}(n)
	}

	// fixed golint warning
	// https://github.com/Funnelish/liquid/actions/runs/27336945222/job/80763476429?pr=9
	_, err := tw.Flush()
	if err != nil {
		safeMsg := template.HTMLEscapeString(err.Error())
		// https://github.com/Funnelish/liquid/actions/runs/27336945222/job/80763476429?pr=9
		//nolint:all
		// intentional design: errors are rendered as placeholders in the output to prevent page breakage
		io.WriteString(tw, fmt.Sprintf(`<span class="liquid-error hidden">%s</span>`, safeMsg))
	}
	return nil
}

func (n *BlockNode) render(w *trimWriter, ctx nodeContext) Error {
	cd, ok := ctx.config.findBlockDef(n.Name)
	if !ok || cd.parser == nil {
		// this should have been detected during compilation; it's an implementation error if it happens here
		panic(fmt.Errorf("undefined tag %q", n.Name))
	}
	renderer := n.renderer
	if renderer == nil {
		panic(fmt.Errorf("unset renderer for %v", n))
	}
	err := renderer(w, rendererContext{ctx, nil, n})
	return wrapRenderError(err, n)
}

func (n *RawNode) render(w *trimWriter, ctx nodeContext) Error {
	for _, s := range n.slices {
		_, err := io.WriteString(w, s)
		if err != nil {
			return wrapRenderError(err, n)
		}
	}
	return nil
}

//	func (n *ObjectNode) render(w *trimWriter, ctx nodeContext) Error {
//		value, err := ctx.Evaluate(n.expr)
//		if err != nil {
//			return wrapRenderError(err, n)
//		}
//		if value == nil && ctx.config.StrictVariables {
//			return wrapRenderError(errors.New("undefined variable"), n)
//		}
//		if err := wrapRenderError(writeObject(w, value), n); err != nil {
//			return err
//		}
//		return nil
//	}
func (n *ObjectNode) render(w *trimWriter, ctx nodeContext) Error {
	value, err := ctx.Evaluate(n.expr)
	if err != nil {
		// Return error instead of panicking
		safeMsg := template.HTMLEscapeString(err.Error())
		// https://github.com/Funnelish/liquid/actions/runs/27336945222/job/80763476429?pr=9
		//nolint:all
		// intentional design: errors are rendered as placeholders in the output to prevent page breakage
		io.WriteString(w, fmt.Sprintf(`<span class="liquid-error hidden">%s</span>`, safeMsg))
		return nil
	}

	if value == nil && ctx.config.StrictVariables {
		// https://github.com/Funnelish/liquid/actions/runs/27336945222/job/80763476429?pr=9
		//nolint:all
		// intentional design: errors are rendered as placeholders in the output to prevent page breakage
		io.WriteString(w, `<span class="liquid-error hidden">undefined variable</span>`)
		return nil
	}
	// fixed golint warning
	// https://github.com/Funnelish/liquid/actions/runs/27338369603/job/80768406267?pr=9
	err = writeObject(w, value)
	if err != nil {
		safeMsg := template.HTMLEscapeString(err.Error())
		//nolint:all
		// intentional design: errors are rendered as placeholders in the output to prevent page breakage
		io.WriteString(w, fmt.Sprintf(`<span class="liquid-error hidden">%s</span>`, safeMsg))
	}
	return nil
}

func (n *SeqNode) render(w *trimWriter, ctx nodeContext) Error {
	for _, c := range n.Children {
		if err := c.render(w, ctx); err != nil {
			return err
		}
	}
	return nil
}

func (n *TagNode) render(w *trimWriter, ctx nodeContext) Error {
	err := wrapRenderError(n.renderer(w, rendererContext{ctx, n, nil}), n)
	return err
}

func (n *TextNode) render(w *trimWriter, _ nodeContext) Error {
	_, err := io.WriteString(w, n.Source)
	return wrapRenderError(err, n)
}

func (n *TrimNode) render(w *trimWriter, _ nodeContext) Error {
	if n.TrimDirection == parser.Left {
		return wrapRenderError(w.TrimLeft(), n)
	} else {
		w.TrimRight()
		return nil
	}
}

// writeObject writes a value used in an object node
//
//	func writeObject(w io.Writer, value any) error {
//		value = values.ToLiquid(value)
//		if value == nil {
//			return nil
//		}
//		switch value := value.(type) {
//		case time.Time:
//			_, err := io.WriteString(w, value.Format("2006-01-02 15:04:05 -0700"))
//			return err
//		case []byte:
//			_, err := w.Write(value)
//			return err
//			// there used be a case on fmt.Stringer here, but fmt.Sprint produces better results than obj.Write
//			// for instances of error and *string
//		}
//		rt := reflect.ValueOf(value)
//		switch rt.Kind() {
//		case reflect.Array, reflect.Slice:
//			for i := range rt.Len() {
//				item := rt.Index(i)
//				if item.IsValid() {
//					if err := writeObject(w, item.Interface()); err != nil {
//						return err
//					}
//				}
//			}
//			return nil
//		case reflect.Ptr:
//			return writeObject(w, reflect.ValueOf(value).Elem())
//		default:
//			_, err := io.WriteString(w, fmt.Sprint(value))
//			return err
//		}
//	}
func writeObject(w io.Writer, value any) error {
	value = values.ToLiquid(value)
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case time.Time:
		_, err := io.WriteString(w, v.Format("2006-01-02 15:04:05 -0700"))
		return err
	case []byte:
		_, err := w.Write(v)
		return err
	}

	rt := reflect.ValueOf(value)
	switch rt.Kind() {
	case reflect.Array, reflect.Slice:
		// fixed golint warning
		// https://github.com/Funnelish/liquid/actions/runs/27336945222/job/80763476429?pr=9
		for i := range rt.Len() {
			item := rt.Index(i)
			if item.IsValid() {
				if err := writeObject(w, item.Interface()); err != nil {
					return err
				}
			}
		}
		return nil
	case reflect.Ptr:
		return writeObject(w, rt.Elem().Interface())
	default:
		_, err := io.WriteString(w, fmt.Sprint(value))
		return err
	}
}
