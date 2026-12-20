package render

import (
	"github.com/Funnelish/liquid/parser"
)

// Config holds configuration information for parsing and rendering.
type Config struct {
	parser.Config
	grammar
	Cache           map[string][]byte
	StrictVariables bool
	TemplateStore   TemplateStore
	// MaxLoopIterations is how many loop iterations (for and tablerow, nested ones included) one render may run;
	// past it the render stops with an error. 0 is no limit.
	MaxLoopIterations int
	// MaxOutputBytes is the most one render may write, and the longest string a template may assign or capture; past
	// it the render stops with an error. 0 is no limit.
	MaxOutputBytes int
}

type grammar struct {
	tags      map[string]TagCompiler
	blockDefs map[string]*blockSyntax
}

// NewConfig creates a new Settings.
//
// TemplateStore defaults to NoTemplateStore: {% include %} cannot read the
// filesystem until the application registers a store (see FileTemplateStore).
func NewConfig() Config {
	g := grammar{
		tags:      map[string]TagCompiler{},
		blockDefs: map[string]*blockSyntax{},
	}
	return Config{
		Config:        parser.NewConfig(g),
		grammar:       g,
		Cache:         map[string][]byte{},
		TemplateStore: NoTemplateStore{},
	}
}
