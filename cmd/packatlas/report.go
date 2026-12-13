package main

import (
	"fmt"
	"html/template"
	"os"
	"sort"
	"strings"
)

type reportRow struct {
	Project    string
	Ecosystem  string
	Name       string
	Constraint string
	Installed  string
	Group      string
}

type reportData struct {
	Root          string
	Manifests     int
	Dependencies  int
	LocalPackages int
	Rows          []reportRow
}

func reportCommand(args []string) int {
	root := "."
	output := ""
	seenRoot := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--out" {
			if output != "" || i+1 >= len(args) {
				return fail(fmt.Errorf("usage: packatlas report [directory|--all] --out <file.html>"))
			}
			i++
			output = args[i]
			continue
		}
		if seenRoot || strings.HasPrefix(arg, "-") && arg != "--all" {
			return fail(fmt.Errorf("invalid report argument: %s", arg))
		}
		root, seenRoot = arg, true
	}
	if output == "" {
		return fail(fmt.Errorf("usage: packatlas report [directory|--all] --out <file.html>"))
	}
	projects, err := scanProjects(root)
	if err != nil {
		return fail(err)
	}
	packages, err := localPackages(root)
	if err != nil {
		return fail(err)
	}
	data := reportData{Root: root, Manifests: len(projects), LocalPackages: len(packages), Rows: []reportRow{}}
	installed := make(map[string]string, len(packages))
	for _, pkg := range packages {
		installed[projectPackageKey(pkg.Project, pkg.Ecosystem, pkg.Name)] = pkg.Version
	}
	for _, project := range projects {
		for _, dependency := range project.Dependencies {
			row := reportRow{Project: project.Manifest, Ecosystem: project.Ecosystem, Name: dependency.Name, Constraint: dependency.Version, Group: dependency.Group, Installed: installed[projectPackageKey(project.Path, project.Ecosystem, dependency.Name)]}
			data.Rows = append(data.Rows, row)
		}
	}
	sort.Slice(data.Rows, func(i, j int) bool {
		a, b := data.Rows[i], data.Rows[j]
		if a.Project != b.Project {
			return a.Project < b.Project
		}
		if a.Ecosystem != b.Ecosystem {
			return a.Ecosystem < b.Ecosystem
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.Group < b.Group
	})
	data.Dependencies = len(data.Rows)
	file, err := os.OpenFile(output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fail(err)
	}
	defer file.Close()
	if err := reportTemplate.Execute(file, data); err != nil {
		os.Remove(output)
		return fail(err)
	}
	if err := file.Sync(); err != nil {
		os.Remove(output)
		return fail(err)
	}
	fmt.Println(output)
	return 0
}

func projectPackageKey(project, ecosystem, name string) string {
	name = strings.ToLower(name)
	if ecosystem == "python" {
		name = pythonSeparator.ReplaceAllString(name, "-")
	}
	return project + "\x00" + ecosystem + "\x00" + name
}

var reportTemplate = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>PackAtlas report</title>
<style>
:root{color-scheme:dark;font-family:ui-sans-serif,system-ui,sans-serif;background:#0b1220;color:#e8edf7}
body{max-width:1200px;margin:auto;padding:32px 20px}h1{font-size:2rem;margin:0 0 8px}p{color:#aab8cc}
.cards{display:flex;gap:12px;flex-wrap:wrap;margin:24px 0}.card{background:#162238;border:1px solid #2b3d59;border-radius:12px;padding:16px 20px;min-width:130px}.card strong{display:block;font-size:1.6rem}.card span{color:#aab8cc}
input{box-sizing:border-box;width:100%;background:#162238;border:1px solid #3a5277;border-radius:10px;color:inherit;padding:12px 14px;margin:8px 0 20px;font:inherit}
.table-wrap{overflow:auto;border:1px solid #2b3d59;border-radius:12px}table{border-collapse:collapse;width:100%;min-width:700px}th,td{text-align:left;padding:12px 14px;border-bottom:1px solid #22324a}th{background:#162238;color:#b4c9e5;position:sticky;top:0}tr:last-child td{border-bottom:0}tr:hover td{background:#111d31}code{font-family:ui-monospace,SFMono-Regular,monospace;font-size:.9em} .muted{color:#7186a5}
</style></head><body>
<h1>PackAtlas</h1><p>Dependency report for <code>{{.Root}}</code>. Generated locally; environment profile values are not included.</p>
<div class="cards"><div class="card"><strong>{{.Manifests}}</strong><span>manifests</span></div><div class="card"><strong>{{.Dependencies}}</strong><span>declarations</span></div><div class="card"><strong>{{.LocalPackages}}</strong><span>local packages found</span></div></div>
<label for="filter">Filter by project, ecosystem, or package</label><input id="filter" type="search" placeholder="Type to filter…" autocomplete="off">
<div class="table-wrap"><table><thead><tr><th>Manifest</th><th>Ecosystem</th><th>Package</th><th>Declared</th><th>Installed locally</th><th>Group</th></tr></thead><tbody>
{{range .Rows}}<tr><td><code>{{.Project}}</code></td><td>{{.Ecosystem}}</td><td><code>{{.Name}}</code></td><td><code>{{.Constraint}}</code></td><td><code>{{if .Installed}}{{.Installed}}{{else}}<span class="muted">—</span>{{end}}</code></td><td>{{.Group}}</td></tr>{{end}}
</tbody></table></div>
<script>const filter=document.getElementById('filter');filter.addEventListener('input',()=>{const q=filter.value.toLowerCase();for(const row of document.querySelectorAll('tbody tr'))row.hidden=!row.textContent.toLowerCase().includes(q)})</script>
</body></html>`))
