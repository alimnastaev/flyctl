package ssh

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"testing"
)

// `fly ssh sftp shell -C <cmd>` registers the --command/-C flag (via
// stdArgsSSH), but runShell never reads it, so it always opens the
// interactive prompt.
func TestSFTPShellHonorsCommandFlag(t *testing.T) {
	cmd := newSFTPShell()
	if f := cmd.Flags().ShorthandLookup("C"); f == nil || f.Name != "command" {
		t.Fatalf("expected sftp shell to accept -C/--command")
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sftp.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}

	var body *ast.BlockStmt
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "runShell" {
			body = fn.Body
		}
	}
	if body == nil {
		t.Fatal("runShell not found")
	}

	reads := false
	ast.Inspect(body, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if s, _ := strconv.Unquote(lit.Value); s == "command" {
				reads = true
			}
		}
		return true
	})
	if !reads {
		t.Errorf("runShell never reads the --command flag, so -C is ignored and the interactive shell always starts")
	}
}
