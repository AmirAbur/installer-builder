// Package wxs turns an installer project into WiX source (.wxs, WiX v3
// schema), which wixl (Linux) or the WiX Toolset (Windows) compiles to MSI.
package wxs

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/AmirAbur/installer-builder/internal/project"
)

// InstalledFile is one file the MSI installs.
type InstalledFile struct {
	Source string // absolute path on the build machine
	Dest   string // slash path relative to the install folder, e.g. bin/app.exe
}

// CollectFiles expands the project's file sets into the list of files to
// install, sorted by destination. Two sources mapping to one destination is an error.
func CollectFiles(p *project.Project) ([]InstalledFile, error) {
	byDest := map[string]InstalledFile{}
	addFile := func(src, dest string) error {
		if !project.IsASCII(dest) {
			return fmt.Errorf("%s: file and folder names with non-Latin characters are not supported for now", dest)
		}
		key := strings.ToLower(dest) // Windows paths are case-insensitive
		if prev, ok := byDest[key]; ok && prev.Source != src {
			return fmt.Errorf("%s and %s are both installed as %s", prev.Source, src, dest)
		}
		byDest[key] = InstalledFile{Source: src, Dest: dest}
		return nil
	}

	for i, fs := range p.Files {
		destDir := strings.Trim(strings.ReplaceAll(fs.Dest, `\`, "/"), "/")
		matches, err := filepath.Glob(p.Abs(fs.Source))
		if err != nil {
			return nil, fmt.Errorf("files[%d].source: %w", i, err)
		}
		if len(matches) == 0 {
			return nil, fmt.Errorf("files[%d].source %q matches no files", i, fs.Source)
		}
		for _, m := range matches {
			info, err := os.Stat(m)
			if err != nil {
				return nil, err
			}
			if !info.IsDir() {
				if err := addFile(m, path.Join(destDir, filepath.Base(m))); err != nil {
					return nil, err
				}
				continue
			}
			// A folder named directly ("app") installs its contents into dest;
			// a folder matched by a glob ("app/*") keeps its own name under dest.
			base := destDir
			if isGlob(fs.Source) {
				base = path.Join(destDir, filepath.Base(m))
			}
			err = filepath.WalkDir(m, func(p string, d os.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				rel, err := filepath.Rel(m, p)
				if err != nil {
					return err
				}
				return addFile(p, path.Join(base, filepath.ToSlash(rel)))
			})
			if err != nil {
				return nil, err
			}
		}
	}

	files := make([]InstalledFile, 0, len(byDest))
	for _, f := range byDest {
		files = append(files, f)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Dest < files[j].Dest })
	return files, nil
}

// SecureProperties lists the properties that must reach the elevated part
// of the install: the project's own plus the two the upgrade logic uses.
// The build writes it into the MSI after compiling, because wixl always
// writes that row itself and rejects a second one in the source.
func SecureProperties(p *project.Project) []string {
	secure := []string{"WIX_DOWNGRADE_DETECTED", "WIX_UPGRADE_DETECTED"}
	for _, pr := range p.Properties {
		secure = append(secure, pr.Name)
	}
	return append(secure, "INSTALLFOLDER")
}

// Generate returns the WiX source for the project.
func Generate(p *project.Project, files []InstalledFile) (string, error) {
	g := &gen{p: p, ids: map[string]string{}}
	return g.run(files)
}

type gen struct {
	p          *project.Project
	ids        map[string]string // generated id -> what it names, to catch collisions
	components []string
}

// id makes a stable MSI identifier (letters, digits, '_' and '.', max 72
// chars) from a kind and a key, by hashing the key.
func (g *gen) id(prefix, key string) string {
	sum := sha1.Sum([]byte(strings.ToLower(key)))
	id := prefix + "_" + strings.ToUpper(hex.EncodeToString(sum[:10]))
	if prev, ok := g.ids[id]; ok && prev != key {
		panic("identifier collision: " + prev + " / " + key)
	}
	g.ids[id] = key
	return id
}

// guid makes a component GUID that stays the same from one build to the
// next, as Windows Installer needs for clean upgrades.
func (g *gen) guid(key string) string {
	return uuidV5(g.p.Product.UpgradeCode, "component:"+strings.ToLower(key))
}

func (g *gen) component(id, key string, x64 bool) *node {
	g.components = append(g.components, id)
	c := el("Component", "Id", id, "Guid", g.guid(key))
	if x64 {
		c.attrs = append(c.attrs, [2]string{"Win64", "yes"})
	}
	return c
}

func (g *gen) run(files []InstalledFile) (string, error) {
	p := g.p
	x64 := p.Install.Arch == "x64"
	perUser := p.Install.Scope == "perUser"
	productKey := `Software\` + p.Product.Manufacturer + `\` + p.Product.Name

	product := el("Product",
		"Id", "*",
		"Name", p.Product.Name,
		"Manufacturer", p.Product.Manufacturer,
		"Version", p.Product.Version,
		"UpgradeCode", strings.ToUpper(strings.Trim(p.Product.UpgradeCode, "{}")),
		"Language", "1033",
		"Codepage", "1252",
	)
	pkg := el("Package",
		"InstallerVersion", "500",
		"Compressed", "yes",
		"InstallScope", p.Install.Scope,
		"Description", firstNonEmpty(p.Product.Description, p.Product.Name),
		"Manufacturer", p.Product.Manufacturer,
		"SummaryCodepage", "1252",
		"Languages", "1033",
	)
	// The platform (x64/x86) is passed to the compiler, not set here.
	product.add(pkg,
		el("Media", "Id", "1", "Cabinet", "product.cab", "EmbedCab", "yes"),
		el("MajorUpgrade", "DowngradeErrorMessage", "A newer version of [ProductName] is already installed."),
	)
	if perUser {
		product.add(el("Property", "Id", "ALLUSERS", "Value", "2"),
			el("Property", "Id", "MSIINSTALLPERUSER", "Value", "1"))
	}
	if p.Product.Icon != "" {
		product.add(el("Icon", "Id", "ProductIcon.ico", "SourceFile", p.Abs(p.Product.Icon)),
			el("Property", "Id", "ARPPRODUCTICON", "Value", "ProductIcon.ico"))
	}

	// Directory tree: TARGETDIR > Program Files > folder... > INSTALLFOLDER > subdirs.
	targetDir := el("Directory", "Id", "TARGETDIR", "Name", "SourceDir")
	pfID := "ProgramFilesFolder"
	if x64 {
		pfID = "ProgramFiles64Folder"
	}
	if perUser {
		pfID = "LocalAppDataFolder"
	}
	cur := el("Directory", "Id", pfID)
	targetDir.add(cur)
	if perUser {
		programs := el("Directory", "Id", "UserProgramsDir", "Name", "Programs")
		cur.add(programs)
		cur = programs
	}
	folders := strings.Split(strings.ReplaceAll(p.Install.Folder, `\`, "/"), "/")
	for i, f := range folders {
		id := g.id("ROOTDIR", strings.Join(folders[:i+1], "/"))
		if i == len(folders)-1 {
			id = "INSTALLFOLDER"
		}
		d := el("Directory", "Id", id, "Name", f)
		cur.add(d)
		cur = d
	}
	installDir := cur

	dirs := map[string]*node{"": installDir}
	var dirFor func(rel string) *node
	dirFor = func(rel string) *node {
		if d, ok := dirs[rel]; ok {
			return d
		}
		parentRel := path.Dir(rel)
		if parentRel == "." {
			parentRel = ""
		}
		parent := dirFor(parentRel)
		d := el("Directory", "Id", g.id("DIR", rel), "Name", path.Base(rel))
		parent.add(d)
		dirs[rel] = d
		return d
	}

	// One component per file, with the file as its key path.
	fileIDs := map[string]string{}  // lower-case dest -> File Id
	fileComps := map[string]*node{} // lower-case dest -> its Component
	for _, f := range files {
		dir := path.Dir(f.Dest)
		if dir == "." {
			dir = ""
		}
		fid := g.id("FILE", f.Dest)
		comp := g.component(g.id("CMP", f.Dest), "file:"+f.Dest, x64)
		comp.add(el("File", "Id", fid, "Name", path.Base(f.Dest), "Source", f.Source, "KeyPath", "yes"))
		dirFor(dir).add(comp)
		fileIDs[strings.ToLower(f.Dest)] = fid
		fileComps[strings.ToLower(f.Dest)] = comp
	}
	lookup := func(what, rel string) (string, *node, error) {
		key := strings.ToLower(strings.Trim(strings.ReplaceAll(rel, `\`, "/"), "/"))
		fid, ok := fileIDs[key]
		if !ok {
			return "", nil, fmt.Errorf("%s %q is not one of the installed files", what, rel)
		}
		return fid, fileComps[key], nil
	}

	// Services live in the component of their executable.
	for i, s := range p.Services {
		_, comp, err := lookup(fmt.Sprintf("services[%d].exe", i), s.Exe)
		if err != nil {
			return "", err
		}
		account := map[string]string{
			"LocalSystem":    "LocalSystem",
			"LocalService":   `NT AUTHORITY\LocalService`,
			"NetworkService": `NT AUTHORITY\NetworkService`,
		}[s.Account]
		comp.add(el("ServiceInstall",
			"Id", g.id("SVC", s.Name),
			"Name", s.Name,
			"DisplayName", s.DisplayName,
			"Description", s.Description,
			"Type", "ownProcess",
			"Start", s.Start,
			"ErrorControl", "normal",
			"Account", account,
			"Arguments", s.Arguments,
			"Vital", "yes",
		))
		ctl := el("ServiceControl", "Id", g.id("SVCCTL", s.Name), "Name", s.Name)
		if s.Start == "auto" {
			ctl.attrs = append(ctl.attrs, [2]string{"Start", "install"})
		}
		ctl.attrs = append(ctl.attrs, [2]string{"Stop", "both"}, [2]string{"Remove", "uninstall"}, [2]string{"Wait", "yes"})
		comp.add(ctl)
	}

	// Shortcuts: one component per location, with a registry key path.
	regRoot := p.DefaultRegistryRoot()
	shortcutComps := map[string]*node{}
	for i, s := range p.Shortcuts {
		fid, _, err := lookup(fmt.Sprintf("shortcuts[%d].target", i), s.Target)
		if err != nil {
			return "", err
		}
		comp, ok := shortcutComps[s.Location]
		if !ok {
			var dir *node
			switch s.Location {
			case "startMenu":
				menu := el("Directory", "Id", "ProgramMenuFolder")
				dir = el("Directory", "Id", "AppMenuDir", "Name", p.Product.Name)
				targetDir.add(menu.add(dir))
			case "desktop":
				dir = el("Directory", "Id", "DesktopFolder", "Name", "Desktop")
				targetDir.add(dir)
			}
			comp = g.component(g.id("CMP", "shortcuts:"+s.Location), "shortcuts:"+s.Location, x64)
			if s.Location == "startMenu" {
				comp.add(el("RemoveFolder", "Id", "RemoveAppMenuDir", "On", "uninstall"))
			}
			comp.add(el("RegistryValue", "Root", regRoot, "Key", productKey,
				"Name", "shortcuts_"+s.Location, "Type", "integer", "Value", "1", "KeyPath", "yes"))
			dir.add(comp)
			shortcutComps[s.Location] = comp
		}
		comp.add(el("Shortcut",
			"Id", g.id("SC", s.Location+":"+s.Name),
			"Name", s.Name,
			"Target", "[#"+fid+"]",
			"Arguments", s.Arguments,
			"WorkingDirectory", "INSTALLFOLDER",
		))
	}

	// Registry values and installer properties.
	{
		comp := g.component(g.id("CMP", "registry"), "registry", x64)
		for _, r := range p.Registry {
			comp.add(el("RegistryValue", "Root", r.Root, "Key", r.Key, "Name", r.Name, "Type", r.Type, "Value", r.Value))
		}
		var hidden []string
		for _, pr := range p.Properties {
			// A secret is hidden from the log and not stored: HKLM\Software
			// is readable by every local user, and wixl cannot set
			// permissions on a registry key.
			if pr.Secret {
				hidden = append(hidden, pr.Name)
				continue
			}
			comp.add(el("RegistryValue", "Root", regRoot, "Key", productKey,
				"Name", pr.Name, "Type", "string", "Value", "["+pr.Name+"]"))
		}
		comp.add(el("RegistryValue", "Root", regRoot, "Key", productKey,
			"Name", "InstallFolder", "Type", "string", "Value", "[INSTALLFOLDER]", "KeyPath", "yes"))
		installDir.add(comp)
		// A stored property keeps its value across upgrades and repairs: the
		// value on the command line wins, then the one saved in the registry
		// by an earlier install, then the default. A property with a value in
		// the Property table could not tell "not given" from "default".
		uiSeq, execSeq := el("InstallUISequence"), el("InstallExecuteSequence")
		prev := "AppSearch"
		schedule := func(action, condition string) {
			for _, seq := range []*node{uiSeq, execSeq} {
				c := el("Custom", "Action", action, "After", prev)
				c.text = condition
				seq.add(c)
			}
			prev = action
		}
		// The install folder is remembered the same way, so an upgrade goes
		// to the folder chosen in the wizard or given on the command line.
		{
			search := el("RegistrySearch", "Id", "RS_INSTALLFOLDER", "Root", regRoot,
				"Key", productKey, "Name", "InstallFolder", "Type", "raw")
			if x64 {
				search.attrs = append(search.attrs, [2]string{"Win64", "yes"})
			}
			product.add(el("Property", "Id", "INSTALLFOLDER_SAVED").add(search))
			product.add(el("CustomAction", "Id", "CA_SAVED_INSTALLFOLDER", "Property", "INSTALLFOLDER", "Value", "[INSTALLFOLDER_SAVED]"))
			schedule("CA_SAVED_INSTALLFOLDER", "NOT INSTALLFOLDER AND INSTALLFOLDER_SAVED")
		}
		for _, pr := range p.Properties {
			if !pr.Secret {
				saved := pr.Name + "_SAVED"
				search := el("RegistrySearch", "Id", g.id("RS", pr.Name), "Root", regRoot,
					"Key", productKey, "Name", pr.Name, "Type", "raw")
				if x64 {
					search.attrs = append(search.attrs, [2]string{"Win64", "yes"})
				}
				product.add(el("Property", "Id", saved).add(search))
				action := g.id("CA_SAVED", pr.Name)
				product.add(el("CustomAction", "Id", action, "Property", pr.Name, "Value", "["+saved+"]"))
				schedule(action, "NOT "+pr.Name+" AND "+saved)
			}
			if pr.Default != "" {
				action := g.id("CA_DEFAULT", pr.Name)
				product.add(el("CustomAction", "Id", action, "Property", pr.Name, "Value", pr.Default))
				schedule(action, "NOT "+pr.Name)
			}
		}
		product.add(uiSeq, execSeq)
		if len(hidden) > 0 {
			product.add(el("Property", "Id", "MsiHiddenProperties", "Value", strings.Join(hidden, ";")))
		}
	}

	product.add(targetDir)
	feature := el("Feature", "Id", "Main", "Title", p.Product.Name, "Level", "1")
	for _, c := range g.components {
		feature.add(el("ComponentRef", "Id", c))
	}
	product.add(feature)

	root := el("Wix", "xmlns", "http://schemas.microsoft.com/wix/2006/wi").add(product)
	if p.Wizard.On() {
		fragment, err := wizardFragment(p)
		if err != nil {
			return "", err
		}
		product.add(el("UIRef", "Id", "IB_UI"))
		root.add(&node{raw: fragment})
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="utf-8"?>` + "\n")
	b.WriteString("<!-- Generated by installer-builder. Do not edit; change installer.yaml instead. -->\n")
	root.write(&b, 0)
	return b.String(), nil
}

func isGlob(s string) bool { return strings.ContainsAny(s, "*?[") }

func firstNonEmpty(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}
