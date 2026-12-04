package toolchain

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ARM-software/bob-build/core/config"
)

func customTestProperties() config.Properties {
	props := config.Properties{Properties: map[string]interface{}{"as_binary": "as"}}
	for _, tgt := range []string{"host", "target"} {
		for _, tool := range []string{"ar", "nm", "ranlib", "objcopy", "objdump", "cc", "cxx"} {
			props.Properties[tgt+"_"+tool+"_binary"] = tgt + "-" + tool
		}
		props.Properties[tgt+"_64bit_only"] = true
		props.Properties[tgt+"_conlyflags"] = "-D" + tgt + "_C_ONLY -isystem headers -DBOB_TEXT=\"two\""
	}
	// Generic DDK policy is still delivered by module defaults, not this provider.
	props.Properties["conlyflags"] = "-DGENERIC_DEFAULTS"
	return props
}

func TestCustomCOnlyFlags(t *testing.T) {
	for _, tgt := range []TgtType{TgtTypeHost, TgtTypeTarget} {
		t.Run(string(tgt), func(t *testing.T) {
			props := customTestProperties()
			want := []string{"-D" + string(tgt) + "_C_ONLY", "-isystem", "headers", "-DBOB_TEXT=\"two\""}
			if got := newToolchainCustom(&props, tgt).GetCOnlyFlags(); !reflect.DeepEqual(got, want) {
				t.Errorf("C-only flags: got %#v, want %#v", got, want)
			}
			delete(props.Properties, string(tgt)+"_conlyflags")
			if got := newToolchainCustom(&props, tgt).GetCOnlyFlags(); len(got) != 0 {
				t.Errorf("missing C-only setting must be optional: %#v", got)
			}
			props.Properties[string(tgt)+"_conlyflags"] = ""
			if got := newToolchainCustom(&props, tgt).GetCOnlyFlags(); len(got) != 0 {
				t.Errorf("empty C-only setting must add no arguments: %#v", got)
			}
		})
	}
}

func TestNativeCOnlyFlagsUnchanged(t *testing.T) {
	for name, tc := range map[string]Toolchain{
		"gcc": toolchainGnuCommon{}, "clang": toolchainClangCommon{},
		"armclang": toolchainArmClang{}, "xcode": toolchainXcode{},
	} {
		if got := tc.GetCOnlyFlags(); len(got) != 0 {
			t.Errorf("%s unexpectedly adds C-only flags: %#v", name, got)
		}
	}
}

func TestCustomFlagChecksUseCOnlyArguments(t *testing.T) {
	compiler := filepath.Join(t.TempDir(), "compiler")
	script := `#!/bin/sh
case "$*" in
    '-DBOB_C_ONLY -x c -c /dev/null -o /dev/null -Werror -Wtest' | \
    '-DBOB_CPP -x c++ -c /dev/null -o /dev/null -Werror -Wtest') exit 0 ;;
esac
exit 1
`
	if err := os.WriteFile(compiler, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	tc := toolchainCustom{
		ccBinary: compiler, cxxBinary: compiler,
		conlyflags: []string{"-DBOB_C_ONLY"}, cxxflags: []string{"-DBOB_CPP"},
		flagCache: newFlagCache(),
	}
	for _, language := range []string{"c", "c++"} {
		if !tc.CheckFlagIsSupported(language, "-Wtest") {
			t.Errorf("%s flag check received incorrect arguments", language)
		}
	}
}
