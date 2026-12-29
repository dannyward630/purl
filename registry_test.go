package purl

import (
	"errors"
	"strings"
	"testing"
)

func TestRegistryURL(t *testing.T) {
	tests := []struct {
		purl    string
		want    string
		wantErr bool
	}{
		// npm
		{"pkg:npm/lodash", "https://www.npmjs.com/package/lodash", false},
		{"pkg:npm/%40babel/core", "https://www.npmjs.com/package/@babel/core", false},

		// pypi
		{"pkg:pypi/requests", "https://pypi.org/project/requests/", false},

		// cargo
		{"pkg:cargo/serde", "https://crates.io/crates/serde", false},

		// gem
		{"pkg:gem/rails", "https://rubygems.org/gems/rails", false},

		// maven
		{"pkg:maven/org.apache.commons/commons-lang3", "https://mvnrepository.com/artifact/org.apache.commons/commons-lang3", false},

		// composer
		{"pkg:composer/symfony/console", "https://packagist.org/packages/symfony/console", false},

		// repository URLs omit the version
		{"pkg:github/git-pkgs/purl@v1.2.0", "https://github.com/git-pkgs/purl", false},
		{"pkg:bitbucket/atlassian/python-bitbucket@0.1.0", "https://bitbucket.org/atlassian/python-bitbucket", false},

		// hex
		{"pkg:hex/phoenix", "https://hex.pm/packages/phoenix", false},

		// hackage
		{"pkg:hackage/aeson", "https://hackage.haskell.org/package/aeson", false},

		// pub
		{"pkg:pub/http", "https://pub.dev/packages/http", false},

		// nuget
		{"pkg:nuget/Newtonsoft.Json", "https://www.nuget.org/packages/Newtonsoft.Json", false},

		// conda
		{"pkg:conda/numpy", "https://anaconda.org/conda-forge/numpy", false},

		// homebrew
		{"pkg:homebrew/wget", "https://formulae.brew.sh/formula/wget", false},

		// deno
		{"pkg:deno/oak", "https://deno.land/x/oak", false},

		// No registry config
		{"pkg:deb/debian/curl", "", true},
		{"pkg:apk/alpine/curl", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.purl, func(t *testing.T) {
			p, err := Parse(tt.purl)
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}
			got, err := p.RegistryURL()
			if (err != nil) != tt.wantErr {
				t.Errorf("RegistryURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("RegistryURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRegistryURLWithVersion(t *testing.T) {
	tests := []struct {
		purl    string
		want    string
		wantErr bool
	}{
		// npm with version
		{"pkg:npm/lodash@4.17.21", "https://www.npmjs.com/package/lodash/v/4.17.21", false},
		{"pkg:npm/%40babel/core@7.24.0", "https://www.npmjs.com/package/@babel/core/v/7.24.0", false},

		// npm without version falls back
		{"pkg:npm/lodash", "https://www.npmjs.com/package/lodash", false},

		// pypi with version
		{"pkg:pypi/requests@2.28.1", "https://pypi.org/project/requests/2.28.1/", false},

		// gem with version
		{"pkg:gem/rails@7.0.4", "https://rubygems.org/gems/rails/versions/7.0.4", false},

		// nuget with version
		{"pkg:nuget/Newtonsoft.Json@13.0.1", "https://www.nuget.org/packages/Newtonsoft.Json/13.0.1", false},

		// maven with version
		{"pkg:maven/org.apache.commons/commons-lang3@3.12.0", "https://mvnrepository.com/artifact/org.apache.commons/commons-lang3/3.12.0", false},

		// hackage with version
		{"pkg:hackage/aeson@2.1.1.0", "https://hackage.haskell.org/package/aeson-2.1.1.0", false},

		// deno with version
		{"pkg:deno/oak@12.0.0", "https://deno.land/x/oak@12.0.0", false},

		// elm with version
		{"pkg:elm/elm/http@2.0.0", "https://package.elm-lang.org/packages/elm/http/2.0.0", false},

		// GitHub releases have a tag URL. Bitbucket falls back to the repository.
		{"pkg:github/git-pkgs/purl@v1.2.0", "https://github.com/git-pkgs/purl/releases/tag/v1.2.0", false},
		{"pkg:bitbucket/atlassian/python-bitbucket@0.1.0", "https://bitbucket.org/atlassian/python-bitbucket", false},

		// cargo without version support in URL
		{"pkg:cargo/serde@1.0.152", "https://crates.io/crates/serde", false},

		// hex without version support in URL
		{"pkg:hex/phoenix@1.7.0", "https://hex.pm/packages/phoenix", false},
	}

	for _, tt := range tests {
		t.Run(tt.purl, func(t *testing.T) {
			p, err := Parse(tt.purl)
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}
			got, err := p.RegistryURLWithVersion()
			if (err != nil) != tt.wantErr {
				t.Errorf("RegistryURLWithVersion() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("RegistryURLWithVersion() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseRegistryURLWithType(t *testing.T) {
	tests := []struct {
		url      string
		purlType string
		wantPURL string
		wantErr  bool
	}{
		// npm
		{"https://www.npmjs.com/package/lodash", "npm", "pkg:npm/lodash", false},
		{"https://npmjs.com/package/lodash", "npm", "pkg:npm/lodash", false},
		{"https://www.npmjs.com/package/@babel/core", "npm", "pkg:npm/%40babel/core", false},
		{"https://www.npmjs.com/package/lodash/v/4.17.21", "npm", "pkg:npm/lodash@4.17.21", false},

		// pypi
		{"https://pypi.org/project/requests/", "pypi", "pkg:pypi/requests", false},
		{"https://pypi.org/project/requests/2.28.1/", "pypi", "pkg:pypi/requests@2.28.1", false},

		// cargo
		{"https://crates.io/crates/serde", "cargo", "pkg:cargo/serde", false},

		// gem
		{"https://rubygems.org/gems/rails", "gem", "pkg:gem/rails", false},
		{"https://rubygems.org/gems/rails/versions/7.0.4", "gem", "pkg:gem/rails@7.0.4", false},

		// maven
		{"https://mvnrepository.com/artifact/org.apache.commons/commons-lang3", "maven", "pkg:maven/org.apache.commons/commons-lang3", false},
		{"https://mvnrepository.com/artifact/org.apache.commons/commons-lang3/3.12.0", "maven", "pkg:maven/org.apache.commons/commons-lang3@3.12.0", false},

		// nuget
		{"https://www.nuget.org/packages/Newtonsoft.Json", "nuget", "pkg:nuget/Newtonsoft.Json", false},
		{"https://nuget.org/packages/Newtonsoft.Json/13.0.1", "nuget", "pkg:nuget/Newtonsoft.Json@13.0.1", false},

		// composer
		{"https://packagist.org/packages/symfony/console", "composer", "pkg:composer/symfony/console", false},

		// GitHub and Bitbucket
		{"https://github.com/mmalecki/basic-auth-parser", "github", "pkg:github/mmalecki/basic-auth-parser", false},
		{"https://github.com/Owner/Repo.Name.git", "github", "pkg:github/owner/repo.name", false},
		{"https://github.com/owner/repo/", "github", "pkg:github/owner/repo", false},
		{"https://github.com/owner/repo/releases/tag/v1.2.0", "github", "pkg:github/owner/repo@v1.2.0", false},
		{"https://bitbucket.org/team/repo", "bitbucket", "pkg:bitbucket/team/repo", false},
		{"https://bitbucket.org/team/repo.git", "bitbucket", "pkg:bitbucket/team/repo", false},
		{"https://bitbucket.org/team/repo/", "bitbucket", "pkg:bitbucket/team/repo", false},

		// No match
		{"https://example.com/package", "npm", "", true},

		// No registry config
		{"https://example.com/package", "deb", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			p, err := ParseRegistryURLWithType(tt.url, tt.purlType)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseRegistryURLWithType() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			if got := p.String(); got != tt.wantPURL {
				t.Errorf("ParseRegistryURLWithType() = %q, want %q", got, tt.wantPURL)
			}
		})
	}
}

func TestRegistryURLEscapesSpecialChars(t *testing.T) {
	// A name with path traversal characters should be escaped in the URL
	p := New("npm", "", "evil/../../secret", "", nil)
	got, err := p.RegistryURL()
	if err != nil {
		t.Fatalf("RegistryURL() error: %v", err)
	}
	if strings.Contains(got, "../../") {
		t.Errorf("expected path traversal to be escaped in URL, got %s", got)
	}
}

func TestParseRegistryURL(t *testing.T) {
	tests := []struct {
		url      string
		wantType string
		wantErr  bool
	}{
		{"https://www.npmjs.com/package/lodash", "npm", false},
		{"https://pypi.org/project/requests/", "pypi", false},
		{"https://crates.io/crates/serde", "cargo", false},
		{"https://rubygems.org/gems/rails", "gem", false},
		{"https://github.com/git-pkgs/purl", "github", false},
		{"https://bitbucket.org/team/repo", "bitbucket", false},
		{"https://example.com/unknown", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			p, err := ParseRegistryURL(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseRegistryURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			if p.Type != tt.wantType {
				t.Errorf("ParseRegistryURL() type = %q, want %q", p.Type, tt.wantType)
			}
		})
	}
}

func TestRepositorySubpagesDoNotMatch(t *testing.T) {
	for _, url := range []string{
		"https://github.com/git-pkgs/purl/issues/57",
		"https://github.com/owner/repo/pull/1",
		"https://github.com/owner/repo/blob/main/README.md",
		"https://github.com/owner/repo/tree/main",
		"https://github.com/owner/repo/releases/tag/",
		"https://bitbucket.org/team/repo/pull-requests/1",
		"https://bitbucket.org/team/repo/src/main/",
	} {
		if _, err := ParseRegistryURL(url); !errors.Is(err, ErrNoMatch) {
			t.Errorf("ParseRegistryURL(%q) error = %v, want ErrNoMatch", url, err)
		}
	}
}
