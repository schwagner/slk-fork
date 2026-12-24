package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"slices"
	"testing"

	"github.com/gammons/slk/internal/core"
	"github.com/gammons/slk/internal/ui"
)

// TestInstallServicesCoversEveryField fails when core.Services gains a
// field that installServices does not install (or installs one twice),
// so a new port added to the bundle cannot be silently dropped.
func TestInstallServicesCoversEveryField(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "engine_services.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var fn *ast.FuncDecl
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == "installServices" {
			fn = fd
		}
	}
	if fn == nil {
		t.Fatal("installServices not found in engine_services.go")
	}
	param := fn.Type.Params.List[1].Names[0].Name // s core.Services
	var used []string
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == param {
				used = append(used, sel.Sel.Name)
			}
		}
		return true
	})

	typ := reflect.TypeFor[core.Services]()
	var fields []string
	for i := range typ.NumField() {
		fields = append(fields, typ.Field(i).Name)
	}
	slices.Sort(used)
	slices.Sort(fields)
	if !slices.Equal(used, fields) {
		t.Errorf("installServices uses %v, core.Services has %v", used, fields)
	}
}

// TestInstallServicesAcceptsEmptyBundle installs a bundle with nothing
// in it: every setter must take nil as its no-op default.
func TestInstallServicesAcceptsEmptyBundle(t *testing.T) {
	installServices(ui.NewApp(), core.Services{})
}

// TestServiceBundleCoversEveryField fails when core.Services gains a
// field serviceBundle has no setter for: run() collects the Slack
// engine's ports through these setters, and a port without one would
// have to go straight on the App, past the engine router.
func TestServiceBundleCoversEveryField(t *testing.T) {
	bundle := reflect.TypeFor[*serviceBundle]()
	typ := reflect.TypeFor[core.Services]()
	for i := range typ.NumField() {
		f := typ.Field(i)
		m, ok := bundle.MethodByName("Set" + f.Name + "Service")
		if !ok {
			t.Errorf("serviceBundle has no Set%sService", f.Name)
			continue
		}
		if m.Type.NumIn() != 2 || m.Type.In(1) != f.Type {
			t.Errorf("Set%sService takes %v, want %v", f.Name, m.Type, f.Type)
			continue
		}
		// The setter fills that field and no other.
		var b serviceBundle
		v := reflect.New(f.Type).Elem()
		v.Set(reflect.ValueOf(fillServices(core.Services{})).Field(i))
		m.Func.Call([]reflect.Value{reflect.ValueOf(&b), v})
		got := reflect.ValueOf(b.Services)
		for j := range typ.NumField() {
			if set := !got.Field(j).IsNil(); set != (j == i) {
				t.Errorf("Set%sService set %s: %v", f.Name, typ.Field(j).Name, set)
			}
		}
	}
}
