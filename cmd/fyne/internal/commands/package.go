package commands

import (
	"errors"
	"flag"
	"fmt"
	"image"
	_ "image/jpeg" // import image encodings
	"image/png"    // import image encodings
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	_ "github.com/fyne-io/image/ico" // import image encodings
	"github.com/urfave/cli/v2"
	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"

	"fyne.io/fyne/v2"

	"fyne.io/tools/cmd/fyne/internal/goos"
	"fyne.io/tools/cmd/fyne/internal/metadata"
	"fyne.io/tools/cmd/fyne/internal/util"
)

const (
	defaultAppBuild   = 1
	defaultAppVersion = "0.0.1"
)

// Package returns the cli command for packaging fyne applications
func Package() *cli.Command {
	p := NewPackager()

	return &cli.Command{
		Name:        "package",
		Aliases:     []string{"p"},
		Usage:       "Packages an application for distribution",
		Description: "You may specify the --executable to package, otherwise --source-dir will be built.",
		Flags: []cli.Flag{
			stringFlags["target"](&p.os),
			stringFlags["executable"](&p.exe),
			stringFlags["name"](&p.Name),
			stringFlags["tags"](&p.tags),
			stringFlags["app-version"](&p.AppVersion),
			intFlags["app-build"](&p.AppBuild),
			stringFlags["src"](&p.srcDir),
			stringFlags["icon"](&p.icon),
			boolFlags["use-raw-icon"](&p.rawIcon),
			stringFlags["app-id"](&p.AppID),
			stringFlags["certificate"](&p.certificate),
			stringFlags["profile"](&p.profile),
			boolFlags["release"](&p.release),
			genericFlags["metadata"](&p.customMetadata),
			boolFlags["verbose"](&p.verbose),
		},
		Action: func(_ *cli.Context) error {
			if p.customMetadata.m == nil {
				p.customMetadata.m = map[string]string{}
			}

			return p.Package()
		},
	}
}

// Packager wraps executables into full GUI app packages.
type Packager struct {
	*appData
	srcDir, dir, exe, os           string
	svgIcon                        string // the original icon when it is an SVG, p.icon is then a rasterised copy
	install, release, distribution bool
	certificate, profile           string // optional flags for releasing
	tags, category                 string
	tempDir                        string
	langs                          []string
	verbose                        bool

	customMetadata      keyValueFlag
	linuxAndBSDMetadata *metadata.LinuxAndBSD
	sourceMetadata      *metadata.AppSource
}

// NewPackager returns a command that can handle the packaging a GUI apps built using Fyne from local source code.
func NewPackager() *Packager {
	return &Packager{appData: &appData{}}
}

// AddFlags adds the flags for interacting with the package command.
//
// Deprecated: Access to the individual cli commands are being removed.
func (p *Packager) AddFlags() {
	flag.StringVar(&p.os, "os", "", "The operating system to target (android, android/arm, android/arm64, android/amd64, android/386, darwin, freebsd, ios, linux, netbsd, openbsd, windows, wasm)")
	flag.StringVar(&p.exe, "executable", "", "Specify an existing binary instead of building before package")
	flag.StringVar(&p.srcDir, "src", "", "The directory to package, if executable is not set")
	flag.StringVar(&p.Name, "name", "", "The name of the application, default is the executable file name")
	flag.StringVar(&p.icon, "icon", "", "The name of the application icon file")
	flag.StringVar(&p.AppID, "app-id", "", "For ios or darwin targets an app-id is required, for ios this must \nmatch a valid provisioning profile")
	flag.StringVar(&p.AppVersion, "app-version", "", "Version number in the form x, x.y or x.y.z semantic version")
	flag.IntVar(&p.AppBuild, "app-build", 0, "Build number, should be greater than 0 and incremented for each build")
	flag.BoolVar(&p.release, "release", false, "Should this package be prepared for release? (disable debug etc)")
	flag.StringVar(&p.tags, "tags", "", "A comma-separated list of build tags")
}

// PrintHelp prints the help for the package command.
//
// Deprecated: Access to the individual cli commands are being removed.
func (*Packager) PrintHelp(indent string) {
	fmt.Println(indent, "The package command prepares an application for installation and testing.")
	fmt.Println(indent, "You may specify the --executable to package, otherwise --sourc-dir will be built.")
	fmt.Println(indent, "Command usage: fyne package [parameters]")
}

// Run runs the package command.
//
// Deprecated: A better version will be exposed in the future.
func (p *Packager) Run(_ []string) {
	err := p.validate()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	err = p.doPackage(nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

// Package starts the packaging process
func (p *Packager) Package() error {
	err := p.validate()
	if err != nil {
		return err
	}

	return p.packageWithoutValidate()
}

func (p *Packager) packageWithoutValidate() error {
	err := p.doPackage(nil)
	if err != nil {
		return err
	}

	data, err := metadata.LoadStandard(p.srcDir)
	if err != nil {
		return nil // no metadata to update
	}
	data.Details.Build++
	return metadata.SaveStandard(data, p.srcDir)
}

func (p *Packager) buildPackage(runner runner, tags []string) ([]string, error) {
	b := &Builder{
		os:      p.os,
		srcdir:  p.srcDir,
		target:  p.exe,
		release: p.release,
		tags:    tags,
		verbose: p.verbose,
		runner:  runner,

		appData: p.appData,
	}

	if p.os != goos.Darwin {
		return []string{p.exe}, b.build()
	}

	for _, arch := range []string{"amd64", "arm64"} {
		b.os = p.os + "/" + arch
		b.target = p.exe + "-" + arch
		if err := b.build(); err != nil {
			return nil, err
		}
	}

	r := newCommand("lipo")
	r.setDir(p.srcDir)
	r.setEnv(os.Environ())
	rargs := []string{"-create", "-output", p.exe, p.exe + "-amd64", p.exe + "-arm64"}
	out, err := r.runOutput(rargs...)
	if err != nil {
		return nil, fmt.Errorf("failed to create universal binary: %s", string(out))
	}

	return rargs[2:], nil
}

func (p *Packager) combinedVersion() string {
	versions := util.SplitDot(p.AppVersion)
	for len(versions) < 3 {
		versions = append(versions, "0")
	}
	appVersion := strings.Join(versions, ".")

	return fmt.Sprintf("%s.%d", appVersion, p.AppBuild)
}

func (p *Packager) doPackage(runner runner) error {
	// sensible defaults - validation deemed them optional
	if p.AppVersion == "" {
		p.AppVersion = defaultAppVersion
	}
	if p.AppBuild <= 0 {
		p.AppBuild = defaultAppBuild
	}
	defer os.RemoveAll(p.tempDir)

	var tags []string
	if p.tags != "" {
		tags = util.SplitComma(p.tags)
	}

	switch {
	case pkgUtil.IsMobile(p.os): // we don't use the normal build command for mobile so inject before gomobile...
		close, err := injectMetadataIfPossible(p.dir, p.appData, createMetadataInitFile)
		if err != nil {
			fyne.LogError("Failed to inject metadata init file, omitting metadata", err)
		} else if close != nil {
			if p.verbose {
				fmt.Println("Injecting metadata file", filepath.Join(relDir(p.dir), metadataInitFileName),
					"(removed after the build)")
			}
			defer close()
		}
	case !pkgUtil.Exists(p.exe):
		files, err := p.buildPackage(runner, tags)
		if err != nil {
			return fmt.Errorf("error building application: %w", err)
		}
		for _, file := range files {
			if p.os != "web" && !pkgUtil.Exists(file) {
				return fmt.Errorf("unable to build directory to expected executable, %s", file)
			}
		}
		if p.os != goos.Windows {
			defer p.removeBuild(files)
		}
	default:
		if p.verbose {
			fmt.Println("Using existing executable", relPath(p.exe))
		}
	}

	switch {
	case goos.IsDarwin(p.os):
		return p.packageDarwin()
	case goos.IsBSD(p.os) || goos.Linux == p.os:
		return p.packageUNIX()
	case goos.Windows == p.os:
		return p.packageWindows(tags)
	case goos.IsAndroid(p.os):
		return p.packageAndroid(p.os, tags)
	case goos.IsIOS(p.os):
		return p.packageIOS(p.os, tags)
	case goos.IsWASM(p.os):
		return p.packageWasm()
	default:
		return fmt.Errorf("unsupported target operating system \"%s\"", p.os)
	}
}

func (p *Packager) removeBuild(files []string) {
	for _, file := range files {
		err := os.Remove(file)
		if err != nil {
			log.Println("Unable to remove temporary build file", p.exe)
		}
	}
}

func (p *Packager) validate() (err error) {
	p.tempDir, err = os.MkdirTemp("", "fyne-package-*")
	defer func() {
		if err != nil {
			_ = os.RemoveAll(p.tempDir)
		}
	}()

	if p.os == "" {
		p.os = targetOS()
	}
	baseDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("unable to get the current directory, needed to find main executable: %w", err)
	}
	if p.dir == "" {
		p.dir = baseDir
	}
	if p.srcDir == "" {
		p.srcDir = baseDir
	} else {
		if p.os == "ios" || p.os == "android" {
			return errors.New("parameter --source-dir is currently not supported for mobile builds. " +
				"Change directory to the main package and try again")
		}
		p.srcDir = pkgUtil.EnsureAbsPath(p.srcDir)
	}
	if err := os.Chdir(p.srcDir); err != nil {
		return err
	}
	if !hasGoCode(p.srcDir) {
		return fmt.Errorf("failed to find go code in source directory: %s", p.srcDir)
	}

	p.CustomMetadata = p.customMetadata.m
	p.Release = p.release

	data, err := metadata.LoadStandard(p.srcDir)
	if err == nil {
		// When icon path specified in metadata file, we should make it relative to metadata file
		if data.Details.Icon != "" {
			data.Details.Icon = pkgUtil.MakePathRelativeTo(p.srcDir, data.Details.Icon)
		}
		if data.Splash != nil && data.Splash.Icon != "" {
			data.Splash.Icon = util.MakePathRelativeTo(p.srcDir, data.Splash.Icon)
		}

		p.mergeMetadata(data)
		p.sourceMetadata = data.Source
		p.langs = data.Languages

		p.linuxAndBSDMetadata = data.LinuxAndBSD
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	exeName := calculateExeName(p.srcDir, p.os)

	if p.exe == "" {
		p.exe = filepath.Join(p.srcDir, exeName)

		if pkgUtil.Exists(p.exe) { // the exe was not specified, assume stale
			p.removeBuild([]string{p.exe})
		}
	} else if p.os == "ios" || p.os == "android" {
		_, _ = fmt.Fprint(os.Stderr, "Parameter --executable is ignored for mobile builds.\n")
	}

	if p.Name == "" {
		p.Name = exeName
	}
	if p.icon == "" || p.icon == "Icon.png" {
		p.icon = filepath.Join(p.srcDir, "Icon.png")
	}
	if !pkgUtil.Exists(p.icon) {
		return errors.New("Missing application icon at \"" + p.icon + "\"")
	}
	if util.IsSVG(p.icon) {
		tmp, err := p.rasteriseIcon(p.icon)
		if err != nil {
			return err
		}
		p.svgIcon = p.icon
		p.icon = tmp
	} else if strings.ToLower(filepath.Ext(p.icon)) != ".png" {
		tmp, err := p.normaliseIcon(p.icon)
		if err != nil {
			return err
		}
		p.icon = tmp
	}

	p.AppID, err = validateAppID(p.AppID, p.os, p.Name, p.release)
	if err != nil {
		return err
	}
	if p.AppVersion != "" && !isValidVersion(p.AppVersion) {
		return errors.New("invalid --app-version parameter, integer and '.' characters only up to x.y.z")
	}

	return nil
}

func calculateExeName(sourceDir, osys string) string {
	exeName := filepath.Base(sourceDir)
	/* #nosec */
	if data, err := os.ReadFile(filepath.Join(sourceDir, "go.mod")); err == nil {
		modulePath := modfile.ModulePath(data)
		moduleName, _, ok := module.SplitPathVersion(modulePath)
		if ok {
			paths := util.SplitSlash(moduleName)
			name := paths[len(paths)-1]
			if name != "" {
				exeName = name
			}
		}
	}

	if osys == goos.Windows {
		exeName = exeName + ".exe"
	}

	return exeName
}

func isValidVersion(ver string) bool {
	if semver.IsValid("v" + ver) {
		return true
	}
	parts := util.SplitDot(ver)
	if len(parts) < 1 || len(parts) > 2 {
		return false
	}
	for _, p := range parts {
		_, err := strconv.Atoi(p)
		if err != nil {
			return false
		}
	}
	return true
}

// normaliseIcon takes a non-png image file and converts it to PNG for use in packaging.
// Successful conversion will return a path to the new file.
// Any errors that occur will be returned with an empty string for new path.
func (p *Packager) normaliseIcon(path string) (string, error) {
	// convert icon
	img, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("failed to open source image: %w", err)
	}
	defer img.Close()
	srcImg, _, err := image.Decode(img)
	if err != nil {
		return "", fmt.Errorf("failed to decode source image: %w", err)
	}

	out, err := os.CreateTemp(p.tempDir, "fyne-ico-*.png")
	if err != nil {
		return "", fmt.Errorf("failed to open image output file: %w", err)
	}
	tmpPath := out.Name()
	defer out.Close()

	err = png.Encode(out, srcImg)
	return tmpPath, err
}

// svgIconSize is the pixel size that an SVG icon is rasterised to, the largest that any platform asks for.
const svgIconSize = 1024

// rasteriseIcon renders an SVG icon to a PNG for the platforms and tools that need a bitmap.
// Successful conversion will return a path to the new file.
func (p *Packager) rasteriseIcon(path string) (string, error) {
	out, err := os.CreateTemp(p.tempDir, "fyne-ico-*.png")
	if err != nil {
		return "", fmt.Errorf("failed to open image output file: %w", err)
	}
	tmpPath := out.Name()
	_ = out.Close()

	if err = util.WriteSVGAsPNG(path, tmpPath, svgIconSize); err != nil {
		return "", err
	}
	return tmpPath, nil
}

func validateAppID(appID, os, name string, release bool) (string, error) {
	// old darwin compatibility
	if os == goos.Darwin && appID == "" {
		return "com.example." + name, nil
	} else if os != goos.IOS && !pkgUtil.IsAndroid(os) && (os != goos.Windows || !release) {
		return appID, nil
	}

	// all mobile, and for windows when releasing, needs a unique id - usually reverse DNS style
	if appID == "" {
		return "", errors.New("missing app-id parameter for package")
	} else if !strings.Contains(appID, ".") {
		return "", errors.New("app-id must be globally unique and contain at least 1 '.'")
	} else if pkgUtil.IsAndroid(os) {
		if strings.Contains(appID, "-") {
			return "", errors.New("app-id can not contain '-'")
		}

		// appID package names can not start with '_' or a number
		packageNames := util.SplitDot(appID)
		for _, name := range packageNames {
			if len(name) == 0 {
				continue
			}

			if name[0] == '_' {
				return "", fmt.Errorf("app-id package names can not start with '_' (%s)", name)
			} else if name[0] >= '0' && name[0] <= '9' {
				return "", fmt.Errorf("app-id package names can not start with a number (%s)", name)
			}
		}
	}

	return appID, nil
}

var errStopWalking = errors.New("stop walking")

func hasGoCode(dir string) bool {
	found := false
	_ = filepath.Walk(dir+string(filepath.Separator), func(path string, fi fs.FileInfo, err error) error {
		if fi.IsDir() || filepath.Ext(path) != ".go" {
			return err
		}
		found = true
		return errStopWalking
	})
	return found
}
