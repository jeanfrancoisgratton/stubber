// stubber
// Written by J.F.Gratton <jean-francois@famillegratton.net>
// Original filename: src/createAssets/alpine.go
// Original timestamp: 2026/05/03 21:39:24

package createAssets

import (
	"fmt"
	"os"
	"path/filepath"

	"stubber/assets"
	"stubber/helpers"

	cerr "github.com/jeanfrancoisgratton/customError/v3"
	hftx "github.com/jeanfrancoisgratton/helperFunctions/v6/terminalfx"
)

func stubAlpine(softwarename string) *cerr.CustomError {
	//var err error

	// alpine uses x86_64, not amd64
	arch := helpers.Arch
	if arch == "amd64" {
		arch = "x86_64"
	}
	placeholders := map[string]string{
		"{{ MAINTAINER }}":      helpers.Maintainer,
		"{{ PACKAGER }}":        helpers.Packager,
		"{{ SOFTWARE NAME }}":   softwarename,
		"{{ PACKAGE VERSION }}": helpers.VersionNumber,
		"{{ PACKAGE RELEASE }}": helpers.ReleaseNumber,
		"{{ DESCRIPTION }}":     helpers.Description,
		"{{ BINARY NAME }}":     helpers.BinaryName,
		"{{ GO VERSION }}":      helpers.GoVersion,
		"{{ URL }}":             helpers.Url,
		"{{ RELEASE DATE }}":    helpers.ReleaseDate,
	}

	fmt.Printf("Stub: %s\n", hftx.Yellow("Alpine"))
	paths := []string{"APKBUILD", "Makefile", "post-install", "pre-install", "pre-upgrade", "post-upgrade", "pre-deinstall", "post-deinstall"}

	for _, pathloop := range paths {
		targetFname := ""
		// target filename is different when dealing with the install scripts (that is, everything except APKBUILD and the Makefile)
		if pathloop != "APKBUILD" && pathloop != "Makefile" {
			targetFname = helpers.BinaryName + "." + pathloop
		} else {
			targetFname = pathloop
		}
		if err := assets.ProcessEmbeddedAsset(filepath.Join("alpine", pathloop), filepath.Join("__alpine", targetFname), placeholders); err != nil {
			return err
		}
		os.Chmod(filepath.Join("__alpine", targetFname), os.FileMode(0755))
	}
	return nil
}
