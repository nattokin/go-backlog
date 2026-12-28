package backlog_test

import (
	"go/ast"
	"go/doc"
	"go/doc/comment"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"strings"
	"testing"
)

// docComment is a doc comment of the root package, with a label that names
// where it belongs.
type docComment struct {
	where string
	text  string
}

// loadPackageDoc parses the non-test source files of the root package.
func loadPackageDoc(t *testing.T) *doc.Package {
	t.Helper()

	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}

	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		if f.Name.Name == "backlog" {
			files = append(files, f)
		}
	}
	if len(files) == 0 {
		t.Fatal("package backlog not found")
	}

	p, err := doc.NewFromFiles(fset, files, "github.com/nattokin/go-backlog", doc.PreserveAST)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// docComments returns every doc comment of the package: the package comment,
// constants, variables, functions, types, methods, and the fields of struct
// and interface types.
func docComments(p *doc.Package) []docComment {
	var out []docComment
	add := func(where, text string) {
		if text != "" {
			out = append(out, docComment{where: where, text: text})
		}
	}
	addValues := func(values []*doc.Value) {
		for _, v := range values {
			add(strings.Join(v.Names, ", "), v.Doc)
		}
	}

	add("package", p.Doc)
	addValues(p.Consts)
	addValues(p.Vars)
	for _, f := range p.Funcs {
		add(f.Name, f.Doc)
	}
	for _, typ := range p.Types {
		add(typ.Name, typ.Doc)
		addValues(typ.Consts)
		addValues(typ.Vars)
		for _, f := range typ.Funcs {
			add(f.Name, f.Doc)
		}
		for _, m := range typ.Methods {
			add(typ.Name+"."+m.Name, m.Doc)
		}
		for _, spec := range typ.Decl.Specs {
			var fields *ast.FieldList
			switch tt := spec.(*ast.TypeSpec).Type.(type) {
			case *ast.StructType:
				fields = tt.Fields
			case *ast.InterfaceType:
				fields = tt.Methods
			}
			if fields == nil {
				continue
			}
			for _, f := range fields.List {
				if f.Doc == nil {
					continue
				}
				for _, name := range f.Names {
					add(typ.Name+"."+name.Name, f.Doc.Text())
				}
			}
		}
	}
	return out
}

// docLinks returns the doc links in d.
func docLinks(d *comment.Doc) []*comment.DocLink {
	var out []*comment.DocLink
	var walkText func([]comment.Text)
	walkText = func(texts []comment.Text) {
		for _, t := range texts {
			switch t := t.(type) {
			case *comment.DocLink:
				out = append(out, t)
			case *comment.Link:
				walkText(t.Text)
			}
		}
	}
	var walkBlock func(comment.Block)
	walkBlock = func(b comment.Block) {
		switch b := b.(type) {
		case *comment.Paragraph:
			walkText(b.Text)
		case *comment.Heading:
			walkText(b.Text)
		case *comment.List:
			for _, item := range b.Items {
				for _, c := range item.Content {
					walkBlock(c)
				}
			}
		}
	}
	for _, b := range d.Content {
		walkBlock(b)
	}
	return out
}

// linkName formats l as it is written in a comment, such as "IssueService.List"
// or "errors.As".
func linkName(l *comment.DocLink) string {
	name := l.Name
	if l.Recv != "" {
		name = l.Recv + "." + name
	}
	if l.ImportPath != "" {
		name = l.ImportPath + "." + name
	}
	return name
}

// TestDocLinksResolve checks that every doc link in the package resolves the
// way go doc and pkg.go.dev resolve it. A link that does not resolve is shown
// as plain text with its brackets, and no other tool reports it.
func TestDocLinksResolve(t *testing.T) {
	p := loadPackageDoc(t)

	// strict resolves links the same way as go doc and pkg.go.dev.
	strict := p.Parser()
	// loose accepts every [X] and [X.Y] as a link.
	loose := &comment.Parser{
		LookupPackage: func(name string) (string, bool) { return name, true },
		LookupSym:     func(recv, name string) bool { return true },
	}

	for _, dc := range docComments(p) {
		resolved := map[string]bool{}
		for _, l := range docLinks(strict.Parse(dc.text)) {
			resolved[linkName(l)] = true
		}
		for _, l := range docLinks(loose.Parse(dc.text)) {
			if name := linkName(l); !resolved[name] {
				t.Errorf("%s: doc link [%s] does not resolve", dc.where, name)
			}
		}
	}
}

// TestDocOptionListsMatchService checks that the options a method lists in its
// doc comment belong to the option service of its receiver, that is, the type
// of the receiver's Option field. Links to [OptionService], whose options
// every method accepts, are not checked.
func TestDocOptionListsMatchService(t *testing.T) {
	p := loadPackageDoc(t)
	strict := p.Parser()

	for _, typ := range p.Types {
		optionType := optionFieldType(typ)
		if optionType == "" {
			continue
		}
		for _, m := range typ.Methods {
			for _, l := range docLinks(strict.Parse(m.Doc)) {
				// A link to an option service itself ([XOptionService]) or to
				// one of its methods ([XOptionService.WithY]).
				service := l.Recv
				if service == "" {
					service = l.Name
				}
				if l.ImportPath != "" || !strings.HasSuffix(service, "OptionService") || service == "OptionService" {
					continue
				}
				if service != optionType {
					t.Errorf("%s.%s: doc comment refers to [%s], want options of %s",
						typ.Name, m.Name, linkName(l), optionType)
				}
			}
		}
	}
}

// TestDocMethodsPointToOptionService checks that the doc comment of every
// method that takes options points to [OptionService], whose options every
// method accepts: after the list of its options, or, when it lists none, with
// a sentence saying that it accepts only those.
func TestDocMethodsPointToOptionService(t *testing.T) {
	const (
		withList    = "It also accepts the options of [OptionService], which every method accepts."
		withoutList = "This method accepts only the options of [OptionService], which every method accepts."
	)

	p := loadPackageDoc(t)
	strict := p.Parser()

	for _, typ := range p.Types {
		for _, m := range typ.Methods {
			if !takesRequestOptions(m.Decl) {
				continue
			}
			where := typ.Name + "." + m.Name

			listsOptions := false
			for _, l := range docLinks(strict.Parse(m.Doc)) {
				if l.ImportPath == "" && l.Recv != "" && strings.HasSuffix(l.Recv, "OptionService") {
					listsOptions = true
				}
			}
			want, other := withoutList, withList
			if listsOptions {
				want, other = withList, withoutList
			}

			text := strings.Join(strings.Fields(m.Doc), " ")
			if !strings.Contains(text, want) {
				t.Errorf("%s: doc comment does not contain %q", where, want)
			}
			if strings.Contains(text, other) {
				t.Errorf("%s: doc comment contains %q", where, other)
			}
		}
	}
}

// methodRoles lists the methods that the official documentation limits to
// administrators, with or without project administrators. The limits of
// restricted users are described at RoleAddIssueOnly and RoleViewOnly instead.
var methodRoles = map[string]string{
	"DocumentService.Delete":                   roleAdminAndProjectAdmin,
	"IssueService.Delete":                      roleAdminAndProjectAdmin,
	"ProjectCustomFieldService.Create":         roleAdminAndProjectAdmin,
	"ProjectCustomFieldService.Delete":         roleAdminAndProjectAdmin,
	"ProjectCustomFieldService.DeleteListItem": roleAdminAndProjectAdmin,
	"ProjectCustomFieldService.Update":         roleAdminAndProjectAdmin,
	"ProjectCustomFieldService.UpdateListItem": roleAdminAndProjectAdmin,
	"ProjectService.Create":                    roleAdmin,
	"ProjectService.Delete":                    roleAdmin,
	"ProjectService.DiskUsage":                 roleAdmin,
	"ProjectService.Update":                    roleAdminAndProjectAdmin,
	"ProjectStatusService.Create":              roleAdmin,
	"ProjectStatusService.Delete":              roleAdmin,
	"ProjectStatusService.Update":              roleAdmin,
	"ProjectStatusService.UpdateOrder":         roleAdmin,
	"ProjectTeamService.Add":                   roleAdminAndProjectAdmin,
	"ProjectTeamService.Remove":                roleAdminAndProjectAdmin,
	"ProjectUserService.Add":                   roleAdminAndProjectAdmin,
	"ProjectUserService.AddAdmin":              roleAdmin,
	"ProjectUserService.Remove":                roleAdminAndProjectAdmin,
	"ProjectUserService.RemoveAdmin":           roleAdmin,
	"ProjectWebhookService.Create":             roleAdminAndProjectAdmin,
	"ProjectWebhookService.Delete":             roleAdminAndProjectAdmin,
	"ProjectWebhookService.List":               roleAdminAndProjectAdmin,
	"ProjectWebhookService.One":                roleAdminAndProjectAdmin,
	"ProjectWebhookService.Update":             roleAdminAndProjectAdmin,
	"SpaceService.DiskUsage":                   roleAdmin,
	"SpaceService.UpdateNotification":          roleAdmin,
	"TeamService.All":                          roleAdminAndProjectAdmin,
	"TeamService.List":                         roleAdminAndProjectAdmin,
	"TeamService.One":                          roleAdmin,
	"UserService.List":                         roleAdminAndProjectAdmin,
}

const (
	roleAdmin                = "Only administrators can use this method."
	roleAdminAndProjectAdmin = "Only administrators and project administrators can use this method."
)

func TestDocMethodsStateRole(t *testing.T) {
	p := loadPackageDoc(t)

	found := map[string]bool{}
	for _, typ := range p.Types {
		for _, m := range typ.Methods {
			where := typ.Name + "." + m.Name
			text := strings.Join(strings.Fields(m.Doc), " ")

			want, limited := methodRoles[where]
			if limited {
				found[where] = true
				if !strings.Contains(text, want) {
					t.Errorf("%s: doc comment does not contain %q", where, want)
				}
			}
			for _, sentence := range []string{roleAdmin, roleAdminAndProjectAdmin} {
				if sentence != want && strings.Contains(text, sentence) {
					t.Errorf("%s: doc comment contains %q", where, sentence)
				}
			}
		}
	}
	for where := range methodRoles {
		if !found[where] {
			t.Errorf("%s: method not found", where)
		}
	}
}

// endpointsFile lists the supported endpoints of the Backlog API.
const endpointsFile = "docs/api-endpoints.md"

var (
	// methodEndpoint matches the line of a doc comment that links to the
	// documentation of the endpoint a method calls.
	methodEndpoint = regexp.MustCompile(`(?m)^Backlog API docs: https://developer\.nulab\.com/docs/backlog/api/2/([a-z0-9-]+)/$`)
	// listedEndpoint matches an entry of endpointsFile.
	listedEndpoint = regexp.MustCompile(`^- \[[^]]+\]\(https://developer\.nulab\.com/docs/backlog/api/2/([a-z0-9-]+)/\) - .+\.$`)
)

// TestDocEndpointsMatchList checks that endpointsFile has the same endpoints as
// the doc comments of the methods. Endpoints are compared by the last part of
// the URL of their documentation.
//
// A deprecated method may call an endpoint that is not in the list, because an
// endpoint that Backlog removed is taken off the list while its method is kept.
func TestDocEndpointsMatchList(t *testing.T) {
	listed := listedEndpoints(t)

	documented := map[string]bool{}
	for _, typ := range loadPackageDoc(t).Types {
		for _, m := range typ.Methods {
			for _, match := range methodEndpoint.FindAllStringSubmatch(m.Doc, -1) {
				endpoint := match[1]
				documented[endpoint] = true
				if !listed[endpoint] && !isDeprecated(m.Doc) {
					t.Errorf("%s.%s: endpoint %q is not in %s", typ.Name, m.Name, endpoint, endpointsFile)
				}
			}
		}
	}
	for endpoint := range listed {
		if !documented[endpoint] {
			t.Errorf("%s: no method links to endpoint %q", endpointsFile, endpoint)
		}
	}
}

// listedEndpoints returns the endpoints in endpointsFile. It reports entries
// that are not in the expected form and endpoints that are listed twice.
func listedEndpoints(t *testing.T) map[string]bool {
	t.Helper()

	b, err := os.ReadFile(endpointsFile)
	if err != nil {
		t.Fatal(err)
	}

	listed := map[string]bool{}
	for i, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "- ") {
			continue
		}
		match := listedEndpoint.FindStringSubmatch(line)
		if match == nil {
			t.Errorf("%s:%d: entry is not in the form %q", endpointsFile, i+1, "- [Name](URL) - Description.")
			continue
		}
		if listed[match[1]] {
			t.Errorf("%s:%d: endpoint %q is listed twice", endpointsFile, i+1, match[1])
		}
		listed[match[1]] = true
	}
	return listed
}

// isDeprecated reports whether a doc comment has a paragraph that starts with
// "Deprecated: ".
func isDeprecated(text string) bool {
	return strings.HasPrefix(text, "Deprecated: ") || strings.Contains(text, "\n\nDeprecated: ")
}

// takesRequestOptions reports whether the last parameter of fn is
// ...RequestOption.
func takesRequestOptions(fn *ast.FuncDecl) bool {
	params := fn.Type.Params.List
	if len(params) == 0 {
		return false
	}
	ellipsis, ok := params[len(params)-1].Type.(*ast.Ellipsis)
	if !ok {
		return false
	}
	ident, ok := ellipsis.Elt.(*ast.Ident)
	return ok && ident.Name == "RequestOption"
}

// optionFieldType returns the type name of the Option field of typ, or "" if
// typ has no such field.
func optionFieldType(typ *doc.Type) string {
	for _, spec := range typ.Decl.Specs {
		st, ok := spec.(*ast.TypeSpec).Type.(*ast.StructType)
		if !ok {
			continue
		}
		for _, f := range st.Fields.List {
			for _, name := range f.Names {
				if name.Name != "Option" {
					continue
				}
				if star, ok := f.Type.(*ast.StarExpr); ok {
					if ident, ok := star.X.(*ast.Ident); ok {
						return ident.Name
					}
				}
			}
		}
	}
	return ""
}
