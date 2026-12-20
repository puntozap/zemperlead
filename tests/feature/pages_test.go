package feature_test

import (
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"zemperlead/tests"
)

// companyWithSampleTables gives a company the units and residents tables a page can bring together.
func companyWithSampleTables(t *testing.T, client *laraveltest.Client, slug string) {
	t.Helper()

	tests.SampleTables(t, tests.InTenant(t, client, tests.Tenant(t, client, slug)))
}

func TestMakePageBringsTablesTogether(t *testing.T) {
	client := tests.New(t)
	companyWithSampleTables(t, client, "sol")
	dir := t.TempDir()
	flags := " --handlers=" + filepath.ToSlash(dir) + "/handlers --views=" + filepath.ToSlash(dir) + "/pages"

	client.Command("make:page summary --tables=unidades,residentes" + flags).AssertSuccessful().AssertErrorOutputContains("summary.go").AssertOutputContains("RequireTenant")

	handler, err := os.ReadFile(dir + "/handlers/summary/summary.go")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "summary.go", handler, parser.AllErrors); err != nil {
		t.Fatalf("the handler must be valid Go: %v\n%s", err, handler)
	}
	squashed := strings.Join(strings.Fields(string(handler)), " ")
	for _, want := range []string{"package summary", "type UnidadesRow struct", "type ResidentesRow struct", `db:"unidad_id"`, "*int64", "policies.Can(\"summary\", rbac.Browse)", `inertia.Render("Summary/Index"`, "Get[ResidentesRow]"} {
		if !strings.Contains(squashed, want) {
			t.Errorf("the handler should contain %q:\n%s", want, handler)
		}
	}

	view, err := os.ReadFile(dir + "/pages/Summary/Index.tsx")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"type UnidadesRow", "unidad_id: number | null", `title="unidades"`, `title="residentes"`} {
		if !strings.Contains(string(view), want) {
			t.Errorf("the page should contain %q:\n%s", want, view)
		}
	}
}

func TestMakePageWritesAHandlerThatCompiles(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("needs the go tool")
	}

	client := tests.New(t)
	companyWithSampleTables(t, client, "sol")

	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	scratch := filepath.Join(root, "handlers", "zzpagecheck")
	t.Cleanup(func() { _ = os.RemoveAll(scratch) })

	client.Command("make:page pagecheck --tables=unidades,residentes --handlers=" + filepath.ToSlash(scratch) + " --views=" + filepath.ToSlash(t.TempDir())).AssertSuccessful()

	build := exec.Command("go", "build", "./handlers/zzpagecheck/...")
	build.Dir = root
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("the generated handler must compile: %v\n%s", err, output)
	}
}

func TestMakePageNeedsRealTablesAndANewName(t *testing.T) {
	client := tests.New(t)
	dir := t.TempDir()
	flags := " --handlers=" + filepath.ToSlash(dir) + "/handlers --views=" + filepath.ToSlash(dir) + "/pages"

	// Without a company there is nowhere to read the tables from.
	client.Command("make:page summary --tables=unidades" + flags).AssertFailed().AssertErrorOutputContains("ninguna empresa")

	companyWithSampleTables(t, client, "sol")

	for name, line := range map[string]string{
		"no tables":       "make:page summary" + flags,
		"a missing table": "make:page summary --tables=unidades,nope" + flags,
		"a system table":  "make:page summary --tables=users" + flags,
		"a bad table":     "make:page summary --tables=Mal--to" + flags,
		"capitals":        "make:page Summary --tables=unidades" + flags,
		"a keyword":       "make:page type --tables=unidades" + flags,
		"a path":          "make:page ../x --tables=unidades" + flags,
	} {
		client.Command(line).AssertFailed()
		if _, err := os.Stat(dir + "/handlers"); err == nil {
			t.Fatalf("%s: nothing may be written", name)
		}
	}

	client.Command("make:page summary --tables=unidades" + flags).AssertSuccessful()
	client.Command("make:page summary --tables=residentes" + flags).AssertFailed().AssertErrorOutputContains("summary.go")
}
