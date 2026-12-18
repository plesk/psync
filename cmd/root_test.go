// Copyright 1999-2026. WebPros International GmbH.

package cmd

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestIsIgnored(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{"src/plib/library/Utils.php", false},
		{"src/plib/library/Utils.php~", true},
		{"src/plib/.Utils.php.swp", true},
		{"src/plib/.Utils.php.swx", true},
		{"src/plib/library/cache.tmp", true},
		{"src/plib/library/Agent.php.tmp.34722.634af", true},
		{".DS_Store", true},
		{"src/htdocs/.DS_Store", true},
		{"Thumbs.db", true},
		{"src/htdocs/images/Thumbs.db", true},
		{"composer.json", false},
		{"src/plib/tmp.php", false},
		{".git/index", true},
		{".idea/workspace.xml", true},
		{"src/plib/.hidden/file.php", true},
		{".env", true},
		{"./src/plib/library/Utils.php", false},
		{"src/plib/../plib/library/Utils.php", false},
	}

	for _, tt := range tests {
		if got := isIgnored(tt.path); got != tt.expected {
			t.Errorf("isIgnored(%q) = %v, expected %v", tt.path, got, tt.expected)
		}
	}
}

func TestIsNumericName(t *testing.T) {
	tests := []struct {
		name     string
		expected bool
	}{
		{"4913", true},
		{"0", true},
		{"", false},
		{"4913.php", false},
		{"v2", false},
	}

	for _, tt := range tests {
		if got := isNumericName(tt.name); got != tt.expected {
			t.Errorf("isNumericName(%q) = %v, expected %v", tt.name, got, tt.expected)
		}
	}
}

func TestTrimPath(t *testing.T) {
	origWorkPath := currentWorkPath
	defer func() { currentWorkPath = origWorkPath }()

	currentWorkPath = "/Users/john/project"

	tests := []struct {
		name     string
		path     string
		expected string
	}{
		{"inside work path", "/Users/john/project/src/plib/file.php", "src/plib/file.php"},
		{"work path itself", "/Users/john/project", "/Users/john/project"},
		{"outside work path", "/etc/hosts", "/etc/hosts"},
		{"relative path is rooted first", "/Users/john/project/src/file.php", "src/file.php"},
		{"path with dot segments", "/Users/john/project/src/../src/file.php", "src/file.php"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := trimPath(tt.path); got != tt.expected {
				t.Errorf("trimPath(%q) = %q, expected %q", tt.path, got, tt.expected)
			}
		})
	}
}

func TestIsDirectory(t *testing.T) {
	dir := t.TempDir()

	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	if !isDirectory(dir) {
		t.Errorf("isDirectory(%q) = false, expected true", dir)
	}

	if isDirectory(file) {
		t.Errorf("isDirectory(%q) = true for a file, expected false", file)
	}
}

func TestFileExists(t *testing.T) {
	dir := t.TempDir()

	existing := filepath.Join(dir, "exists.txt")
	if err := os.WriteFile(existing, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	if !fileExists(existing) {
		t.Errorf("fileExists(%q) = false, expected true", existing)
	}

	if !fileExists(dir) {
		t.Errorf("fileExists(%q) = false for a directory, expected true", dir)
	}

	missing := filepath.Join(dir, "missing.txt")
	if fileExists(missing) {
		t.Errorf("fileExists(%q) = true, expected false", missing)
	}
}

func TestIsPleskComposer(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		create   bool
		expected bool
	}{
		{"plesk composer", `{"name": "plesk/plesk"}`, true, true},
		{"other composer", `{"name": "vendor/package"}`, true, false},
		{"no name field", `{"description": "something"}`, true, false},
		{"invalid json", `{not json`, true, false},
		{"no composer.json", "", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if tt.create {
				if err := os.WriteFile("composer.json", []byte(tt.content), 0644); err != nil {
					t.Fatal(err)
				}
			}

			if got := isPleskComposer(); got != tt.expected {
				t.Errorf("isPleskComposer() = %v, expected %v", got, tt.expected)
			}
		})
	}
}

func TestGetPleskExtensionName(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			"valid meta.xml",
			`<?xml version="1.0"?><module><id>my-extension</id><name>My Extension</name></module>`,
			"my-extension",
		},
		{
			"id is not the first element",
			`<?xml version="1.0"?><module><name>My Extension</name><id>my-extension</id></module>`,
			"my-extension",
		},
		{
			"no id element",
			`<?xml version="1.0"?><module><name>My Extension</name></module>`,
			"",
		},
		{
			"malformed xml with unclosed id",
			`<module><id>my-extension`,
			"",
		},
		{
			"empty file",
			``,
			"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metaFile := filepath.Join(t.TempDir(), "meta.xml")
			if err := os.WriteFile(metaFile, []byte(tt.content), 0644); err != nil {
				t.Fatal(err)
			}

			if got := getPleskExtensionName(metaFile); got != tt.expected {
				t.Errorf("getPleskExtensionName() = %q, expected %q", got, tt.expected)
			}
		})
	}
}

func TestGetPleskExtensionNameMissingFile(t *testing.T) {
	if got := getPleskExtensionName(filepath.Join(t.TempDir(), "meta.xml")); got != "" {
		t.Errorf("getPleskExtensionName() = %q for a missing file, expected empty string", got)
	}
}

func TestGetMappingRulesPlesk(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := os.WriteFile("composer.json", []byte(`{"name": "plesk/plesk"}`), 0644); err != nil {
		t.Fatal(err)
	}

	rules := getMappingRules()
	if !maps.Equal(rules, pleskMappingRules) {
		t.Errorf("getMappingRules() = %v, expected plesk mapping rules %v", rules, pleskMappingRules)
	}
}

func TestGetMappingRulesDestination(t *testing.T) {
	t.Chdir(t.TempDir())

	origDestination := destinationFlag
	defer func() { destinationFlag = origDestination }()
	destinationFlag = "/var/www/html"

	rules := getMappingRules()
	expected := map[string]string{"": "/var/www/html"}
	if !maps.Equal(rules, expected) {
		t.Errorf("getMappingRules() = %v, expected generic mapping rules %v", rules, expected)
	}
}

func TestGetMappingRulesExtension(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := os.Mkdir("src", 0755); err != nil {
		t.Fatal(err)
	}
	meta := `<?xml version="1.0"?><module><id>my-extension</id></module>`
	if err := os.WriteFile(filepath.Join("src", "meta.xml"), []byte(meta), 0644); err != nil {
		t.Fatal(err)
	}

	expected := map[string]string{
		"src/plib":   "/usr/local/psa/admin/plib/modules/my-extension",
		"src/htdocs": "/usr/local/psa/admin/htdocs/modules/my-extension",
		"src/sbin":   "/usr/local/psa/admin/sbin/modules/my-extension",
		"src/_meta":  "/usr/local/psa/admin/share/modules/my-extension/_meta",
		"_meta":      "/usr/local/psa/admin/share/modules/my-extension/_meta",
	}

	rules := getMappingRules()
	if !maps.Equal(rules, expected) {
		t.Errorf("getMappingRules() = %v, expected %v", rules, expected)
	}
}

func TestGetMappingRulesExtensionWithRootMetaFile(t *testing.T) {
	t.Chdir(t.TempDir())

	meta := `<?xml version="1.0"?><module><id>my-extension</id></module>`
	if err := os.WriteFile("meta.xml", []byte(meta), 0644); err != nil {
		t.Fatal(err)
	}

	expected := map[string]string{
		"plib":   "/usr/local/psa/admin/plib/modules/my-extension",
		"htdocs": "/usr/local/psa/admin/htdocs/modules/my-extension",
		"sbin":   "/usr/local/psa/admin/sbin/modules/my-extension",
		"_meta":  "/usr/local/psa/admin/share/modules/my-extension/_meta",
	}

	rules := getMappingRules()
	if !maps.Equal(rules, expected) {
		t.Errorf("getMappingRules() = %v, expected %v", rules, expected)
	}
}

func TestGetMappingRulesExtensionWithRootMetaAndSrcDir(t *testing.T) {
	t.Chdir(t.TempDir())

	for _, dir := range []string{"_meta", "src", filepath.Join("src", "plib")} {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	meta := `<?xml version="1.0"?><module><id>my-extension</id></module>`
	if err := os.WriteFile("meta.xml", []byte(meta), 0644); err != nil {
		t.Fatal(err)
	}

	expected := map[string]string{
		"src/plib":   "/usr/local/psa/admin/plib/modules/my-extension",
		"src/htdocs": "/usr/local/psa/admin/htdocs/modules/my-extension",
		"src/sbin":   "/usr/local/psa/admin/sbin/modules/my-extension",
		"src/_meta":  "/usr/local/psa/admin/share/modules/my-extension/_meta",
		"_meta":      "/usr/local/psa/admin/share/modules/my-extension/_meta",
	}

	rules := getMappingRules()
	if !maps.Equal(rules, expected) {
		t.Errorf("getMappingRules() = %v, expected %v", rules, expected)
	}
}

func TestGetRemoteHostFromEnvVariable(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("REMOTE_HOST", "root@env-host")

	if err := os.WriteFile(".env", []byte("REMOTE_HOST=root@file-host\n"), 0644); err != nil {
		t.Fatal(err)
	}

	if got := getRemoteHost(); got != "root@env-host" {
		t.Errorf("getRemoteHost() = %q, expected environment variable to take precedence", got)
	}
}

func TestGetRemoteHostFromEnvFile(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("REMOTE_HOST", "")

	if err := os.WriteFile(".env", []byte("REMOTE_HOST=root@file-host\n"), 0644); err != nil {
		t.Fatal(err)
	}

	if got := getRemoteHost(); got != "root@file-host" {
		t.Errorf("getRemoteHost() = %q, expected %q from .env file", got, "root@file-host")
	}
}

func TestGetRemoteHostMissingEverywhere(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("REMOTE_HOST", "")

	if got := getRemoteHost(); got != "" {
		t.Errorf("getRemoteHost() = %q, expected empty string", got)
	}
}

func TestGetEnvFileValue(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{"simple value", "REMOTE_HOST=root@plesk\n", "root@plesk"},
		{"double quoted value", `REMOTE_HOST="root@plesk"`, "root@plesk"},
		{"single quoted value", `REMOTE_HOST='root@plesk'`, "root@plesk"},
		{"export prefix", "export REMOTE_HOST=root@plesk\n", "root@plesk"},
		{"surrounding whitespace", "  REMOTE_HOST = root@plesk  \n", "root@plesk"},
		{"among other variables", "FOO=bar\nREMOTE_HOST=root@plesk\nBAZ=qux\n", "root@plesk"},
		{"commented out", "# REMOTE_HOST=root@plesk\n", ""},
		{"key not present", "FOO=bar\n", ""},
		{"line without equals sign", "REMOTE_HOST\n", ""},
		{"empty file", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			envFile := filepath.Join(t.TempDir(), ".env")
			if err := os.WriteFile(envFile, []byte(tt.content), 0644); err != nil {
				t.Fatal(err)
			}

			if got := getEnvFileValue(envFile, "REMOTE_HOST"); got != tt.expected {
				t.Errorf("getEnvFileValue() = %q, expected %q", got, tt.expected)
			}
		})
	}
}

func TestGetEnvFileValueMissingFile(t *testing.T) {
	if got := getEnvFileValue(filepath.Join(t.TempDir(), ".env"), "REMOTE_HOST"); got != "" {
		t.Errorf("getEnvFileValue() = %q for a missing file, expected empty string", got)
	}
}

func TestChangeWorkDir(t *testing.T) {
	t.Chdir(t.TempDir())

	origWorkPath := currentWorkPath
	defer func() { currentWorkPath = origWorkPath }()

	if err := changeWorkDir(""); err != nil {
		t.Errorf("changeWorkDir(\"\") = %v, expected nil", err)
	}
	if currentWorkPath != origWorkPath {
		t.Errorf("changeWorkDir(\"\") changed currentWorkPath to %q, expected it untouched", currentWorkPath)
	}

	target := t.TempDir()
	if err := changeWorkDir(target); err != nil {
		t.Fatalf("changeWorkDir(%q) = %v, expected nil", target, err)
	}

	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if currentWorkPath != wd {
		t.Errorf("currentWorkPath = %q, expected the new working directory %q", currentWorkPath, wd)
	}

	missing := filepath.Join(target, "missing")
	if err := changeWorkDir(missing); err == nil {
		t.Errorf("changeWorkDir(%q) = nil for a missing directory, expected an error", missing)
	}
}

func TestValidateRemoteHostEmpty(t *testing.T) {
	err := validateRemoteHost("")
	if err == nil {
		t.Fatal("validateRemoteHost(\"\") = nil, expected an error")
	}
}

func TestValidateRemoteHostWithSpaces(t *testing.T) {
	tests := []string{
		"root@host extra",
		" root@host",
		"root@host ",
		"root@host\textra",
	}

	for _, host := range tests {
		err := validateRemoteHost(host)
		if err == nil {
			t.Errorf("validateRemoteHost(%q) = nil, expected an error", host)
			continue
		}
		if !strings.Contains(err.Error(), "must not contain spaces") {
			t.Errorf("validateRemoteHost(%q) = %v, expected a message about spaces", host, err)
		}
	}
}

func TestValidateRemoteHostUnreachable(t *testing.T) {
	err := validateRemoteHost("root@psync-nonexistent-host.invalid")
	if err == nil {
		t.Fatal("validateRemoteHost() = nil for an unreachable host, expected an error")
	}
	if !strings.Contains(err.Error(), "SSH key-based authentication") {
		t.Errorf("validateRemoteHost() = %v, expected a hint about SSH key-based authentication", err)
	}
}

func TestValidateRemoteHostInvalidDockerContainer(t *testing.T) {
	for _, host := range []string{"d://", "d://-rm", "d://name/extra", "d://a;b"} {
		err := validateRemoteHost(host)
		if err == nil {
			t.Errorf("validateRemoteHost(%q) = nil, expected an error", host)
			continue
		}
		if !strings.Contains(err.Error(), "invalid Docker container") {
			t.Errorf("validateRemoteHost(%q) = %v, expected a message about an invalid container", host, err)
		}
	}
}

func TestRemoteCommand(t *testing.T) {
	cmd := remoteCommand("d://plesk", "test -d /usr/local/psa", sshCheckOptions...)
	expected := []string{"docker", "exec", "-i", "plesk", "sh", "-c", "test -d /usr/local/psa"}
	if !slices.Equal(cmd.Args, expected) {
		t.Errorf("remoteCommand() for a container = %v, expected %v", cmd.Args, expected)
	}

	cmd = remoteCommand("root@host", "true", sshCheckOptions...)
	tail := []string{"-o", "BatchMode=yes", "-o", "ConnectTimeout=5", "root@host", "true"}
	if cmd.Args[0] != "ssh" || len(cmd.Args) < len(tail) || !slices.Equal(cmd.Args[len(cmd.Args)-len(tail):], tail) {
		t.Errorf("remoteCommand() for an SSH host = %v, expected ssh ... root@host true", cmd.Args)
	}
}

func TestValidateProductPresenceNilRules(t *testing.T) {
	err := validateProductPresence(nil)
	if err == nil {
		t.Fatal("validateProductPresence(nil) = nil, expected an error")
	}
}

func TestFormatMappingRules(t *testing.T) {
	got := formatMappingRules(map[string]string{
		"src/plib":   "/usr/local/psa/admin/plib/modules/ext",
		"src/htdocs": "/usr/local/psa/admin/htdocs/modules/ext",
		"_meta":      "/usr/local/psa/admin/share/modules/ext/_meta",
	})
	want := strings.Join([]string{
		"  _meta      -> /usr/local/psa/admin/share/modules/ext/_meta",
		"  src/htdocs -> /usr/local/psa/admin/htdocs/modules/ext",
		"  src/plib   -> /usr/local/psa/admin/plib/modules/ext",
	}, "\n")
	if got != want {
		t.Errorf("formatMappingRules() =\n%s\nwant:\n%s", got, want)
	}

	if got := formatMappingRules(map[string]string{"": "/remote/dir"}); got != "  . -> /remote/dir" {
		t.Errorf("formatMappingRules(destination) = %q", got)
	}

	if got := formatMappingRules(nil); got != "" {
		t.Errorf("formatMappingRules(nil) = %q, want empty", got)
	}
}
