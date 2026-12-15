package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The WinGet and Chocolatey packages (DEC-377): the templates in .github/winget
// and .github/chocolatey and the script that renders them for a published
// release. What the packages DO - install, upgrade and uninstall - is asked by
// the CI job that installs the Chocolatey packages and, before a submission,
// on Windows Server 2025. These guards hold what neither sees coming: the
// lines those measurements rest on, the identifiers that are public for good
// once a feed has them, and the values the renderer keeps a copy of. They read
// the files as text and run nothing.
//
// Adapted on 2026-12-15 from the same guards in Cert Doctor, a project of the
// same owner under the same licence.
const (
	packagesScript       = ".github/scripts/build_packages.py"
	wingetFullInstaller  = ".github/winget/installer.full.yaml.in"
	wingetCLIInstaller   = ".github/winget/installer.cli.yaml.in"
	wingetLocale         = ".github/winget/locale.en-US.yaml.in"
	wingetVersion        = ".github/winget/version.yaml.in"
	chocoNuspec          = ".github/chocolatey/package.nuspec.in"
	chocoFullInstall     = ".github/chocolatey/tools/chocolateyinstall.full.ps1.in"
	chocoFullUninstall   = ".github/chocolatey/tools/chocolateyuninstall.full.ps1.in"
	chocoCLIInstall      = ".github/chocolatey/tools/chocolateyinstall.cli.ps1.in"
	chocoCLIBeforeModify = ".github/chocolatey/tools/chocolateybeforemodify.cli.ps1.in"
	packageIcon          = "internal/gui/appicon/lentils.svg"
)

// packageTemplates is every template the renderer reads. A template added to
// .github/winget or .github/chocolatey and missing here is a finding of
// checkPackageSources.
var packageTemplates = []string{
	wingetFullInstaller, wingetCLIInstaller, wingetLocale, wingetVersion,
	chocoNuspec, chocoFullInstall, chocoFullUninstall, chocoCLIInstall, chocoCLIBeforeModify,
}

// packageTemplateDirs are the folders the renderer walks for templates.
var packageTemplateDirs = []string{".github/winget", ".github/chocolatey", ".github/chocolatey/tools"}

// packageIdentifiers are the four names the feeds know the packages by, public
// for good once a feed has published one (DEC-377 decision 2). A new one would
// start a second package beside the first, and every install of the first
// would never hear of a new version.
var packageIdentifiers = []string{
	`Package("full", "DonislawDev.QADataGenerator", "qa-data-generator", MSI.APP_NAME,`,
	`Package("cli", "DonislawDev.QADataGenerator.CLI", "qa-data-generator-cli", MSI.APP_NAME + " CLI",`,
}

func packagingFiles(t *testing.T) map[string]string {
	t.Helper()
	root := rootOrFail(t)
	files := map[string]string{}
	for _, rel := range append([]string{packagesScript, installerScript, commandResources, windowResources}, packageTemplates...) {
		files[rel] = strings.ReplaceAll(readRepoFile(t, root, rel), "\r\n", "\n")
	}
	return files
}

// codeLines is a template or a script without its comment lines, so a word in
// the explanation of a line never counts as the line.
func codeLines(text string) string {
	var keep []string
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		keep = append(keep, line)
	}
	return strings.Join(keep, "\n")
}

// checkPackageShape is the templates against the lines the measurements rest
// on. Each one changed would still render a package a feed accepts, which is
// why it needs a guard: what breaks is an install, an upgrade or an uninstall
// on somebody else's machine.
func checkPackageShape(files map[string]string) []string {
	var found []string
	need := func(file, text, why string) {
		if !strings.Contains(codeLines(files[file]), text) {
			found = append(found, fmt.Sprintf("%s no longer holds %q: %s", file, text, why))
		}
	}

	// WinGet, the whole product: the installer FIRST, the archive second.
	full := codeLines(files[wingetFullInstaller])
	wix, zip := strings.Index(full, "InstallerType: wix"), strings.Index(full, "InstallerType: zip")
	if wix < 0 || zip < 0 || wix > zip {
		found = append(found, wingetFullInstaller+" does not list the Windows installer before the archive - a fresh "+
			"install would then take the archive, which puts nothing in the Start menu")
	}
	for _, text := range []string{"Scope: machine", "ElevationRequirement: elevatesSelf", "InstallerUrl: {{MSI_URL}}",
		"- UpgradeCode: '{{UPGRADE_CODE}}'"} {
		need(wingetFullInstaller, text, "the Windows installer entry is the shape that was measured, and WinGet "+
			"finds the installed program again by its UpgradeCode")
	}
	for _, file := range []string{wingetFullInstaller, wingetCLIInstaller} {
		need(file, "NestedInstallerType: portable", "the archive holds the program as it is")
		need(file, "ArchiveBinariesDependOnPath: true", "without it WinGet reaches the program through a link, and "+
			"the window started that way does not find its software renderer")
	}
	need(wingetCLIInstaller, "{{WINGET_INSTALLERS}}", "the command line comes for every architecture the release builds")

	// Chocolatey, the whole product: the release's installer, by checksum.
	for _, text := range []string{"Install-ChocolateyPackage", "-FileType 'msi'", "-Url64bit '{{MSI_URL}}'",
		"-Checksum64 '{{MSI_SHA256}}'", "-ChecksumType64 'sha256'", "-ValidExitCodes @(0, 3010, 1641)"} {
		need(chocoFullInstall, text, "the package installs the published installer, checked by its checksum, and "+
			"an upgrade that leaves a running copy for the next restart is a success")
	}
	// Found by the product's identity, never by a name a person reads.
	need(chocoFullUninstall, "RelatedProducts('{{UPGRADE_CODE}}')", "the uninstall finds the installer by its UpgradeCode")
	if strings.Contains(codeLines(files[chocoFullUninstall]), "Get-UninstallRegistryKey") {
		found = append(found, chocoFullUninstall+" looks the program up by its name in Programs and Features - another "+
			"program may carry that name, and the UpgradeCode is the product's identity")
	}
	// Chocolatey, the command line: the release's archive, by checksum.
	for _, text := range []string{"Install-ChocolateyZipPackage", "-Url64bit '{{URL_AMD64}}'",
		"-Checksum64 '{{SHA256_AMD64}}'", "-ChecksumType64 'sha256'"} {
		need(chocoCLIInstall, text, "the package installs the published archive, checked by its checksum")
	}

	// No package ends a program: a run in progress may be halfway through a
	// dataset and its manifest.
	ends := regexp.MustCompile(`(?i)\b(Stop-Process|taskkill|Stop-Service)\b|\.Kill\(`)
	for _, file := range []string{chocoFullInstall, chocoFullUninstall, chocoCLIInstall, chocoCLIBeforeModify} {
		if m := ends.FindString(codeLines(files[file])); m != "" {
			found = append(found, fmt.Sprintf("%s ends a program (%s) - no package does", file, m))
		}
	}
	return found
}

// TestThePackagesAreTheShapeThatWasMeasured holds the templates to the lines
// the install measurements rest on.
func TestThePackagesAreTheShapeThatWasMeasured(t *testing.T) {
	files := packagingFiles(t)
	for _, c := range []struct{ file, old, replacement, want string }{
		{wingetFullInstaller, "ArchiveBinariesDependOnPath: true", "ArchiveBinariesDependOnPath: false", wingetFullInstaller + ` no longer holds "ArchiveBinariesDependOnPath`},
		{wingetCLIInstaller, "ArchiveBinariesDependOnPath: true", "ArchiveBinariesDependOnPath: false", wingetCLIInstaller},
		{wingetFullInstaller, "  InstallerType: wix", "  InstallerType: msi", "before the archive"},
		{wingetFullInstaller, "  Scope: machine", "  Scope: user", "Scope: machine"},
		{chocoFullInstall, "-ValidExitCodes @(0, 3010, 1641)", "-ValidExitCodes @(0)", "ValidExitCodes"},
		{chocoFullInstall, "-Checksum64 '{{MSI_SHA256}}'", "-Checksum64 ''", "checked by its checksum"},
		{chocoFullUninstall, "$installer = New-Object", "[array]$key = Get-UninstallRegistryKey -SoftwareName 'QA Data Generator'\n$installer = New-Object", "by its name"},
		{chocoCLIInstall, "-Checksum64 '{{SHA256_AMD64}}'", "-Checksum64 ''", chocoCLIInstall},
		{chocoCLIBeforeModify, "$running = @()\ntry {", "Stop-Process -Name qadg\n$running = @()\ntry {", "ends a program"},
	} {
		broken := map[string]string{}
		for k, v := range files {
			broken[k] = v
		}
		broken[c.file] = planted(t, c.file, files[c.file], c.old, c.replacement)
		requireFinding(t, checkPackageShape(broken), c.want)
	}
	requireNone(t, checkPackageShape(files), "the packages' shape")
}

// versionNumber is a dotted version in a template. The version comes from the
// tag and the WinGet schema from the renderer, so a template holding one is a
// value the renderer no longer controls.
var versionNumber = regexp.MustCompile(`\b\d+\.\d+\.\d+\b`)

// checkPackageSources holds the templates to what Windows PowerShell 5.1 and
// the renderer need: ASCII, no version of their own, and every template on
// disk guarded here.
func checkPackageSources(files map[string]string, onDisk []string) []string {
	var found []string
	for _, file := range packageTemplates {
		for i, line := range strings.Split(files[file], "\n") {
			if strings.IndexFunc(line, func(r rune) bool { return r > 127 }) >= 0 {
				found = append(found, fmt.Sprintf("%s line %d is not ASCII - Windows PowerShell 5.1 reads a script "+
					"without a byte order mark in the machine's code page", file, i+1))
			}
			if m := versionNumber.FindString(line); m != "" {
				found = append(found, fmt.Sprintf("%s line %d carries the version %s - versions come from the tag "+
					"and the renderer", file, i+1, m))
			}
		}
	}
	guarded := map[string]bool{}
	for _, file := range packageTemplates {
		guarded[file] = true
	}
	for _, file := range onDisk {
		if !guarded[file] {
			found = append(found, file+" is a package template no guard reads - add it to packageTemplates")
		}
	}
	return found
}

// templatesOnDisk is every template the renderer would read, found on disk, so
// a new one cannot go unguarded by being left off packageTemplates.
func templatesOnDisk(t *testing.T) []string {
	t.Helper()
	root := rootOrFail(t)
	var found []string
	for _, dir := range packageTemplateDirs {
		entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
		if err != nil {
			t.Fatalf("reading %s: %v", dir, err)
		}
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".in") {
				found = append(found, dir+"/"+e.Name())
			}
		}
	}
	if len(found) < len(packageTemplates) {
		t.Fatalf("found %d template(s) on disk and %d are guarded, so this is not reading the template folders",
			len(found), len(packageTemplates))
	}
	return found
}

// TestThePackageSourcesAreASCIIAndCarryNoVersion holds every template to
// ASCII and to no version of its own, and every template on disk to a guard.
func TestThePackageSourcesAreASCIIAndCarryNoVersion(t *testing.T) {
	files := packagingFiles(t)
	onDisk := templatesOnDisk(t)

	broken := map[string]string{}
	for k, v := range files {
		broken[k] = v
	}
	broken[chocoCLIInstall] += "\nWrite-Host 'Type qadg \xe2\x80\x94 done'\n"
	requireFinding(t, checkPackageSources(broken, onDisk), "is not ASCII")

	broken[chocoCLIInstall] = files[chocoCLIInstall]
	broken[wingetVersion] += "\nManifestVersion: 1.28.0\n"
	requireFinding(t, checkPackageSources(broken, onDisk), "carries the version 1.28.0")

	requireFinding(t, checkPackageSources(files, append(onDisk, ".github/chocolatey/tools/chocolateyuninstall.cli.ps1.in")),
		"no guard reads")
	requireNone(t, checkPackageSources(files, onDisk), "the package templates")
}

// checkPackageValues holds what the renderer takes from elsewhere to where it
// comes from: the installer's name, its UpgradeCode and the product's name from
// build_msi.py, read rather than copied, and the two copies it does keep - the
// licence and the copyright line - equal to the LegalCopyright both programs
// carry. The four identifiers are pinned for good.
func checkPackageValues(files map[string]string) []string {
	var found []string
	script := files[packagesScript]
	for _, text := range []string{"MSI.NAME", "MSI.UPGRADE_CODE", "MSI.APP_NAME", "MSI.PUBLISHER", "MSI.REPOSITORY",
		"MSI.site()", "MSI.parse_version(tag)"} {
		if !strings.Contains(script, text) {
			found = append(found, fmt.Sprintf("%s no longer reads %s from %s, where the installer's own value lives",
				packagesScript, text, installerScript))
		}
	}
	for _, name := range []string{"NAME", "UPGRADE_CODE", "APP_NAME", "PUBLISHER", "REPOSITORY"} {
		if pyConst(script, name) != "" {
			found = append(found, fmt.Sprintf("%s keeps a copy of %s - it is read from %s, so the two cannot differ",
				packagesScript, name, installerScript))
		}
	}
	licence, copyright := pyConst(script, "LICENCE"), pyConst(script, "COPYRIGHT")
	want := copyright + ". Licensed under " + licence + "."
	for _, res := range []string{commandResources, windowResources} {
		if got := resourceString(files[res], "LegalCopyright"); licence == "" || copyright == "" || got != want {
			found = append(found, fmt.Sprintf("LICENCE and COPYRIGHT in %s make %q, and LegalCopyright in %s is %q - "+
				"the packages say what the program says", packagesScript, want, res, got))
		}
	}
	for _, id := range packageIdentifiers {
		if !strings.Contains(script, id) {
			found = append(found, fmt.Sprintf("%s no longer holds %s - the feeds know the packages by these names for good",
				packagesScript, id))
		}
	}
	// A CDN pinned to the tag: Chocolatey's moderation refuses raw GitHub
	// addresses, and an icon on a branch keeps changing under an approved package.
	if !strings.Contains(script, `"https://cdn.jsdelivr.net/gh/%s@%s/%s" % (repo, tag, ICON)`) ||
		pyConst(script, "ICON") != packageIcon {
		found = append(found, packagesScript+" no longer points the Chocolatey icon at "+packageIcon+" on a CDN, "+
			"pinned to the tag")
	}
	return found
}

// TestThePackagesTakeTheirValuesFromWhereTheyLive holds the renderer to the
// one place each of its values lives, and the four package names for good.
func TestThePackagesTakeTheirValuesFromWhereTheyLive(t *testing.T) {
	files := packagingFiles(t)
	if _, err := os.Stat(filepath.Join(rootOrFail(t), filepath.FromSlash(packageIcon))); err != nil {
		t.Errorf("the package icon %s is not in the tree: %v", packageIcon, err)
	}
	for _, c := range []struct{ file, old, replacement, want string }{
		{packagesScript, `LICENCE = "GPL-3.0-only"`, `LICENCE = "GPL-3.0-or-later"`, "LegalCopyright in"},
		{packagesScript, `COPYRIGHT = "Copyright (C) 2026 DonislawDev"`, `COPYRIGHT = "Copyright (C) 2027 DonislawDev"`, "LegalCopyright in"},
		{windowResources, `"Copyright (C) 2026 DonislawDev. Licensed under GPL-3.0-only."`, `"Copyright (C) 2026 Someone. Licensed under GPL-3.0-only."`, "LegalCopyright in " + windowResources},
		{packagesScript, `"DonislawDev.QADataGenerator.CLI", "qa-data-generator-cli",`, `"DonislawDev.QADataGenerator.Cli", "qa-data-generator-cli",`, "for good"},
		{packagesScript, `"DonislawDev.QADataGenerator", "qa-data-generator", MSI.APP_NAME,`, `"DonislawDev.QADataGenerator", "qadatagenerator", MSI.APP_NAME,`, "for good"},
		{packagesScript, `"UPGRADE_CODE": "{%s}" % MSI.UPGRADE_CODE,`, `"UPGRADE_CODE": "{%s}" % UPGRADE_CODE,` + "\nUPGRADE_CODE = \"" + installerUpgradeCode + "\"", "keeps a copy of UPGRADE_CODE"},
		{packagesScript, "@%s/%s\" % (repo, tag, ICON)", "@main/%s\" % (repo, ICON)", "pinned to the tag"},
	} {
		broken := map[string]string{}
		for k, v := range files {
			broken[k] = v
		}
		broken[c.file] = planted(t, c.file, files[c.file], c.old, c.replacement)
		requireFinding(t, checkPackageValues(broken), c.want)
	}
	requireNone(t, checkPackageValues(files), "the packages' values")
}
