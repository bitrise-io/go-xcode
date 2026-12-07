package xcodecommand

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		want  Options
		diags []DiagnosticKind
	}{
		{name: "nothing"},
		{
			name: "switch",
			args: []string{"-quiet"},
			want: Options{{Kind: Switch, Name: "-quiet"}},
		},
		{
			name: "flag followed by a bare word takes it as its value",
			args: []string{"-packageAuthorizationProvider", "netrc"},
			want: Options{{Kind: ValueOption, Name: "-packageAuthorizationProvider", Value: "netrc"}},
		},
		{
			// xcodebuild requires their value: alone at the end it refuses them, and before a flag it
			// takes that flag as the value (verified on Xcode 27.2)
			name: "package registry flags always take a value",
			args: []string{"-packageDependencySCMToRegistryTransformation", "useRegistryIdentity", "-packageAuthorizationProvider", "-quiet", "-defaultPackageRegistryURL"},
			want: Options{
				{Kind: ValueOption, Name: "-packageDependencySCMToRegistryTransformation", Value: "useRegistryIdentity"},
				{Kind: ValueOption, Name: "-packageAuthorizationProvider", Value: "-quiet", tookFlag: true},
				{Kind: Unknown, Name: "-defaultPackageRegistryURL"},
			},
			diags: []DiagnosticKind{MissingValue},
		},
		{
			name: "flag followed by another flag is a switch",
			args: []string{"-skipPackageSignatureValidation", "-quiet"},
			want: Options{{Kind: Switch, Name: "-skipPackageSignatureValidation"}, {Kind: Switch, Name: "-quiet"}},
		},
		{
			name: "flag followed by a build setting is a switch",
			args: []string{"-verbose", "ARCHS=x86_64"},
			want: Options{{Kind: Switch, Name: "-verbose"}, {Kind: BuildSetting, Name: "ARCHS", Value: "x86_64"}},
		},
		{
			name: "flag at the end is a switch",
			args: []string{"-verbose"},
			want: Options{{Kind: Switch, Name: "-verbose"}},
		},
		{
			name: "-destination takes a value that looks like a build setting",
			args: []string{"-destination", "platform=iOS Simulator,name=iPhone 15"},
			want: Options{{Kind: ValueOption, Name: "-destination", Value: "platform=iOS Simulator,name=iPhone 15"}},
		},
		{
			name: "-scheme takes a value that is an action name",
			args: []string{"-scheme", "test"},
			want: Options{{Kind: ValueOption, Name: "-scheme", Value: "test"}},
		},
		{
			name: "colon option",
			args: []string{"-only-testing:AppTests/LoginTests"},
			want: Options{{Kind: ColonOption, Name: "-only-testing", Value: "AppTests/LoginTests"}},
		},
		{
			name: "colon option whose value contains an equals sign",
			args: []string{"-only-testing:AppTests/test=1"},
			want: Options{{Kind: ColonOption, Name: "-only-testing", Value: "AppTests/test=1"}},
		},
		{
			name: "user default",
			args: []string{"-UseModernBuildSystem=NO"},
			want: Options{{Kind: UserDefault, Name: "-UseModernBuildSystem", Value: "NO"}},
		},
		{
			name: "user default whose value contains a colon",
			args: []string{"-IDECustomDerivedDataLocation=/a:b"},
			want: Options{{Kind: UserDefault, Name: "-IDECustomDerivedDataLocation", Value: "/a:b"}},
		},
		{
			name:  "user default that looks like a build setting is reported and kept",
			args:  []string{"-ENABLE_BITCODE=NO"},
			want:  Options{{Kind: UserDefault, Name: "-ENABLE_BITCODE", Value: "NO"}},
			diags: []DiagnosticKind{SuspiciousUserDefault},
		},
		{
			name: "build settings, any case, split at the first equals sign",
			args: []string{"CODE_SIGNING_ALLOWED=NO", "my_setting=1", "OTHER_LDFLAGS=", "OTHER_SWIFT_FLAGS=-D A=B"},
			want: Options{
				{Kind: BuildSetting, Name: "CODE_SIGNING_ALLOWED", Value: "NO"},
				{Kind: BuildSetting, Name: "my_setting", Value: "1"},
				{Kind: BuildSetting, Name: "OTHER_LDFLAGS", Value: ""},
				{Kind: BuildSetting, Name: "OTHER_SWIFT_FLAGS", Value: "-D A=B"},
			},
		},
		{
			// xcodebuild ignores the condition: it splits at the first "=" and drops the "[..."
			// part of the name. The argument is kept as written.
			name: "build settings with a condition set the plain setting, and are reported",
			args: []string{"PRODUCT_BUNDLE_IDENTIFIER[sdk=iphoneos*]=com.example.app", "OTHER_SWIFT_FLAGS[sdk=iphoneos*][arch=arm64]=-D A", "INFOPLIST_KEY_A[x]=y", "INFOPLIST_KEY_C[sdk=iphoneos*]"},
			want: Options{
				{Kind: BuildSetting, Name: "PRODUCT_BUNDLE_IDENTIFIER", Value: "iphoneos*]=com.example.app", verbatim: "PRODUCT_BUNDLE_IDENTIFIER[sdk=iphoneos*]=com.example.app"},
				{Kind: BuildSetting, Name: "OTHER_SWIFT_FLAGS", Value: "iphoneos*][arch=arm64]=-D A", verbatim: "OTHER_SWIFT_FLAGS[sdk=iphoneos*][arch=arm64]=-D A"},
				{Kind: BuildSetting, Name: "INFOPLIST_KEY_A", Value: "y", verbatim: "INFOPLIST_KEY_A[x]=y"},
				{Kind: BuildSetting, Name: "INFOPLIST_KEY_C", Value: "iphoneos*]", verbatim: "INFOPLIST_KEY_C[sdk=iphoneos*]"},
			},
			diags: []DiagnosticKind{ConditionalBuildSetting, ConditionalBuildSetting, ConditionalBuildSetting, ConditionalBuildSetting},
		},
		{
			name: "build action",
			args: []string{"clean"},
			want: Options{{Kind: Action, Name: "clean"}},
		},
		{
			name: "steps-xcode-archive style mix",
			args: []string{"-destination", "generic/platform=iOS", "-skipPackagePluginValidation", "COMPILER_INDEX_STORE_ENABLE=NO"},
			want: Options{
				{Kind: ValueOption, Name: "-destination", Value: "generic/platform=iOS"},
				{Kind: Switch, Name: "-skipPackagePluginValidation"},
				{Kind: BuildSetting, Name: "COMPILER_INDEX_STORE_ENABLE", Value: "NO"},
			},
		},
		{
			name:  "any other value flag takes a following flag as its value, as xcodebuild does",
			args:  []string{"-derivedDataPath", "-quiet", "-scheme", "-skipMacroValidation"},
			want:  Options{{Kind: ValueOption, Name: "-derivedDataPath", Value: "-quiet", tookFlag: true}, {Kind: ValueOption, Name: "-scheme", Value: "-skipMacroValidation", tookFlag: true}},
			diags: []DiagnosticKind{MissingValue, MissingValue},
		},
		{
			// "" from an unset env var, a bare word from an unquoted value, a value flag as the last
			// argument or -destination before a flag, a flag quoted with a value without "=", a lone
			// dash, an empty colon value: xcodebuild refuses each, and the parser keeps it verbatim.
			name: "what xcodebuild refuses is kept verbatim as Unknown",
			args: []string{"", "App", "-destination", "-quiet", "-sdk macosx", "-sdk\nmacosx", "-sdk\u00a0macosx", "-", "-only-testing:", "-derivedDataPath"},
			want: Options{
				{Kind: Unknown, Name: ""}, {Kind: Unknown, Name: "App"},
				{Kind: Unknown, Name: "-destination"}, {Kind: Switch, Name: "-quiet"},
				{Kind: Unknown, Name: "-sdk macosx"}, {Kind: Unknown, Name: "-sdk\nmacosx"}, {Kind: Unknown, Name: "-sdk\u00a0macosx"},
				{Kind: Unknown, Name: "-"}, {Kind: Unknown, Name: "-only-testing:"}, {Kind: Unknown, Name: "-derivedDataPath"},
			},
		},
		{
			name: "-=x is a user default with an empty name, which xcodebuild accepts",
			args: []string{"-=x"},
			want: Options{{Kind: UserDefault, Name: "-", Value: "x"}},
		},
		{
			name: "installhdrs and installapi are build actions, not a switch's value",
			args: []string{"-quiet", "installhdrs", "installapi"},
			want: Options{{Kind: Switch, Name: "-quiet"}, {Kind: Action, Name: "installhdrs"}, {Kind: Action, Name: "installapi"}},
		},
		{
			name: "flag and value quoted together, value with '=': xcodebuild ignores it as a user default",
			args: []string{"-destination generic/platform=iOS", "-destination 'platform=iOS'", "-destination\vgeneric/platform=iOS", "-destination\u00a0generic/platform=iOS"},
			want: Options{
				{Kind: UserDefault, Name: "-destination generic/platform", Value: "iOS"},
				{Kind: UserDefault, Name: "-destination 'platform", Value: "iOS'"},
				{Kind: UserDefault, Name: "-destination\vgeneric/platform", Value: "iOS"},
				{Kind: UserDefault, Name: "-destination\u00a0generic/platform", Value: "iOS"},
			},
			diags: []DiagnosticKind{SuspiciousUserDefault, SuspiciousUserDefault, SuspiciousUserDefault, SuspiciousUserDefault},
		},
		{
			name: "values may contain spaces",
			args: []string{"-only-testing:Pulley ManagerTests", "-PROVISIONING_PROFILE_SPECIFIER=match AppStore com.example", "-destination", "platform=iOS Simulator,name=iPhone 15"},
			want: Options{
				{Kind: ColonOption, Name: "-only-testing", Value: "Pulley ManagerTests"},
				{Kind: UserDefault, Name: "-PROVISIONING_PROFILE_SPECIFIER", Value: "match AppStore com.example"},
				{Kind: ValueOption, Name: "-destination", Value: "platform=iOS Simulator,name=iPhone 15"},
			},
			diags: []DiagnosticKind{SuspiciousUserDefault},
		},
		{
			name: "a path value named like an action stays the value",
			args: []string{"-derivedDataPath", "build", "-clonedSourcePackagesDirPath", "test"},
			want: Options{
				{Kind: ValueOption, Name: "-derivedDataPath", Value: "build"},
				{Kind: ValueOption, Name: "-clonedSourcePackagesDirPath", Value: "test"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parse(tt.args)
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.args, got.Args(), "parsing must round-trip")

			var kinds []DiagnosticKind
			for _, d := range got.Diagnostics() {
				kinds = append(kinds, d.Kind)
			}
			require.Equal(t, tt.diags, kinds)
		})
	}
}

// TestOptions_Filter reproduces xcode-archive's filterSPMAdditionalOptions on typed
// options: keep SPM flags and build settings for -showBuildSettings, drop the rest.
func TestOptions_Filter(t *testing.T) {
	spmFlags := []string{"-skipPackagePluginValidation", "-skipMacroValidation", "-skipPackageUpdates",
		"-disableAutomaticPackageResolution", "-onlyUsePackageVersionsFromResolvedFile", "-clonedSourcePackagesDirPath"}
	opts := parse([]string{
		"-destination", "generic/platform=iOS",
		"-skipPackagePluginValidation",
		"-clonedSourcePackagesDirPath", "/tmp/spm",
		"BUNDLE_IDENTIFIER=io.bitrise.sample",
		"-quiet",
	})
	require.Empty(t, opts.Diagnostics())

	kept := opts.Filter(func(o Option) bool { return o.Kind == BuildSetting || slices.Contains(spmFlags, o.Name) })

	require.Equal(t, []string{
		"-skipPackagePluginValidation",
		"-clonedSourcePackagesDirPath", "/tmp/spm",
		"BUNDLE_IDENTIFIER=io.bitrise.sample",
	}, kept.Args(), "the destination value generic/platform=iOS is not mistaken for a build setting")
}

func TestOptions_sets(t *testing.T) {
	opts := parse([]string{"-destination", "id=1", "-quiet", "ARCHS=arm64", "-sdk=iphoneos", "-resultBundlePath", "-verbose"})

	require.True(t, opts.sets(Option{Kind: ValueOption, Name: "-destination"}))
	require.True(t, opts.sets(Option{Kind: Switch, Name: "-quiet"}))
	require.True(t, opts.sets(Option{Kind: BuildSetting, Name: "ARCHS"}))
	require.False(t, opts.sets(Option{Kind: ValueOption, Name: "-sdk"}), "a user default is another form of the flag")
	require.False(t, opts.sets(Option{Kind: Switch, Name: "-destination"}), "a flag with a value is another form of the switch")
	require.False(t, opts.sets(Option{Kind: ValueOption, Name: "-resultBundlePath"}), "a copy that took the next flag as its value does not count")
}

// ParseOptions splits the input with POSIX shell rules, then parses; only a quoting error
// fails.
func TestParseOptions(t *testing.T) {
	opts, err := ParseOptions(`-destination "platform=iOS Simulator,name=iPhone 15" -only-testing:'App Tests/Login' CODE_SIGN_IDENTITY=Apple\ Distribution`)
	require.NoError(t, err)
	require.Equal(t, []string{"-destination", "platform=iOS Simulator,name=iPhone 15", "-only-testing:App Tests/Login", "CODE_SIGN_IDENTITY=Apple Distribution"}, opts.Args())

	opts, err = ParseOptions("")
	require.NoError(t, err)
	require.Empty(t, opts)

	_, err = ParseOptions(`-destination "platform=iOS`)
	require.EqualError(t, err, `xcodebuild_options "-destination \"platform=iOS" cannot be split like a shell command line: Unterminated double-quoted string`)
}

// additional is a test's xcodebuild_options, already shell-split.
func additional(args ...string) Options {
	return parse(args)
}
