package main

import (
	"embed"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// z80n.xml is a Chroma lexer for Z80/Z80N assembly in sjasmplus syntax.
// Its priority puts it ahead of NASM for *.asm.
//
//go:embed z80n.xml
var z80nLexerFS embed.FS

func init() {
	lexers.Register(chroma.MustNewXMLLexer(z80nLexerFS, "z80n.xml"))
}
