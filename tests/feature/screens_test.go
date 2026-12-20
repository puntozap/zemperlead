package feature_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"zemperlead/bread"
	"zemperlead/tests"
)

// screenDirs makes a stock folder with the three pages and an empty place to copy them to.
func screenDirs(t *testing.T) (stock, to string) {
	t.Helper()

	stock, to = filepath.ToSlash(filepath.Join(t.TempDir(), "stock")), filepath.ToSlash(filepath.Join(t.TempDir(), "custom"))
	if err := os.MkdirAll(stock, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"Index", "Show", "Form"} {
		if err := os.WriteFile(filepath.Join(stock, page+".tsx"), []byte("// stock "+page+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return stock, to
}

// leadIn gives the company a LEAD at /b/<slug>, which is what a screen needs to be made.
func leadIn(t *testing.T, client *laraveltest.Client, company, slug string) {
	t.Helper()

	ctx := tests.InTenant(t, client, tests.Tenant(t, client, company))
	tests.SampleTables(t, ctx)

	def, err := bread.Suggest(ctx, "residentes")
	if err != nil {
		t.Fatal(err)
	}
	def.Slug = slug
	if _, err := bread.Save(ctx, def); err != nil {
		t.Fatal(err)
	}
}

func screenFiles(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	return names
}

func TestMakeScreenCopiesTheStockPagesToTheTable(t *testing.T) {
	client := tests.New(t)
	stock, to := screenDirs(t)
	leadIn(t, client, "sol", "clients")

	client.Command("make:screen clients --stock=" + stock + " --to=" + to).AssertSuccessful().AssertErrorOutputContains("clients/Index.tsx")

	got := screenFiles(t, to+"/clients")
	if len(got) != 3 || got[0] != "Form.tsx" || got[1] != "Index.tsx" || got[2] != "Show.tsx" {
		t.Fatalf("the three pages should be copied, got %v", got)
	}
	body, _ := os.ReadFile(to + "/clients/Show.tsx")
	if string(body) != "// stock Show\n" {
		t.Fatalf("a page is copied as it is, got %q", body)
	}
}

func TestMakeScreenCopiesOnlyThePagesAsked(t *testing.T) {
	client := tests.New(t)
	stock, to := screenDirs(t)
	leadIn(t, client, "sol", "clients")

	client.Command("make:screen clients --only=Form,Index --stock=" + stock + " --to=" + to).AssertSuccessful()

	if got := screenFiles(t, to+"/clients"); len(got) != 2 || got[0] != "Form.tsx" || got[1] != "Index.tsx" {
		t.Fatalf("only Form and Index were asked for, got %v", got)
	}
}

func TestMakeScreenNeverOverwritesWhatSomeoneEdited(t *testing.T) {
	client := tests.New(t)
	stock, to := screenDirs(t)
	leadIn(t, client, "sol", "clients")

	if err := os.MkdirAll(to+"/clients", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to+"/clients/Index.tsx", []byte("// mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	client.Command("make:screen clients --stock=" + stock + " --to=" + to).AssertFailed().AssertErrorOutputContains("Index.tsx")

	if got := screenFiles(t, to+"/clients"); len(got) != 1 {
		t.Fatalf("a refused copy writes nothing, got %v", got)
	}
	if body, _ := os.ReadFile(to + "/clients/Index.tsx"); string(body) != "// mine\n" {
		t.Fatalf("the edited page must stay as it was, got %q", body)
	}
}

func TestMakeScreenNeedsALeadWithThatAddress(t *testing.T) {
	client := tests.New(t)
	stock, to := screenDirs(t)
	flags := " --stock=" + stock + " --to=" + to

	// No company at all.
	client.Command("make:screen clients" + flags).AssertFailed().AssertErrorOutputContains("LEAD")

	// A company whose LEAD has another address: a typo must not leave screens nobody sees.
	leadIn(t, client, "sol", "residents")
	client.Command("make:screen clients" + flags).AssertFailed().AssertErrorOutputContains("clients")

	if got := screenFiles(t, to); len(got) != 0 {
		t.Fatalf("a refused request writes nothing, got %v", got)
	}
}

func TestMakeScreenAcceptsALeadOfAnyCompany(t *testing.T) {
	client := tests.New(t)
	stock, to := screenDirs(t)

	// The first company by name has none; the LEAD is in the second.
	tests.Tenant(t, client, "luna")
	leadIn(t, client, "sol", "clients")

	client.Command("make:screen clients --stock=" + stock + " --to=" + to).AssertSuccessful()

	if got := screenFiles(t, to+"/clients"); len(got) != 3 {
		t.Fatalf("the three pages should be copied, got %v", got)
	}
}

func TestMakeScreenNeedsAValidRequest(t *testing.T) {
	client := tests.New(t)
	stock, to := screenDirs(t)
	flags := " --stock=" + stock + " --to=" + to

	for name, line := range map[string]string{
		"a path":        "make:screen ../clients" + flags,
		"a nested path": "make:screen a/b" + flags,
		"capitals":      "make:screen Clients" + flags,
		"a dot":         "make:screen .hidden" + flags,
		"unknown page":  "make:screen clients --only=Edit" + flags,
		"no stock":      "make:screen clients --stock=" + to + "/nowhere --to=" + to,
	} {
		client.Command(line).AssertFailed()
		if got := screenFiles(t, to); len(got) != 0 {
			t.Fatalf("%s: nothing may be written, got %v", name, got)
		}
	}
}

func TestMakeControllerWritesTheSkeletonWithItsRegistration(t *testing.T) {
	client := tests.New(t)
	_, to := screenDirs(t)

	client.Command("make:controller client-types --to=" + to).AssertSuccessful().AssertErrorOutputContains("client_types.go")

	body, err := os.ReadFile(to + "/client_types.go")
	if err != nil {
		t.Fatal(err)
	}
	source := string(body)
	if _, err := parser.ParseFile(token.NewFileSet(), "client_types.go", source, parser.AllErrors); err != nil {
		t.Fatalf("the skeleton must be valid Go: %v\n%s", err, source)
	}
	squashed := strings.Join(strings.Fields(source), " ")
	for _, want := range []string{"package custom", `Name: "ClientTypes"`, `Table: "client_types"`, `Name: "ClientTypesController"`, "bread.RegisterModel", "bread.RegisterController"} {
		if !strings.Contains(squashed, want) {
			t.Errorf("the skeleton should contain %q:\n%s", want, source)
		}
	}
}

func TestMakeControllerTakesTheTableAndNeverOverwrites(t *testing.T) {
	client := tests.New(t)
	_, to := screenDirs(t)

	client.Command("make:controller clients --table=customers --to=" + to).AssertSuccessful()
	if body, _ := os.ReadFile(to + "/clients.go"); !strings.Contains(strings.Join(strings.Fields(string(body)), " "), `Table: "customers"`) {
		t.Fatalf("--table should name the model's table:\n%s", body)
	}

	if err := os.WriteFile(to+"/clients.go", []byte("// mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	client.Command("make:controller clients --to=" + to).AssertFailed().AssertErrorOutputContains("clients.go")
	if body, _ := os.ReadFile(to + "/clients.go"); string(body) != "// mine\n" {
		t.Fatalf("an edited file must stay as it was, got %q", body)
	}
}

func TestMakeControllerNeedsAValidRequest(t *testing.T) {
	client := tests.New(t)
	_, to := screenDirs(t)

	for name, line := range map[string]string{
		"a path":    "make:controller ../clients --to=" + to,
		"capitals":  "make:controller Clients --to=" + to,
		"a dot":     "make:controller .hidden --to=" + to,
		"bad table": "make:controller clients --table=Mal--to --to=" + to,
	} {
		client.Command(line).AssertFailed()
		if got := screenFiles(t, to); len(got) != 0 {
			t.Fatalf("%s: nothing may be written, got %v", name, got)
		}
	}
}
