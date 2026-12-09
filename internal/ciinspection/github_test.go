package ciinspection

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type testTransport func(*http.Request) (*http.Response, error)

func (transport testTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

func replyHTTP(status int, content string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(content))}
}

func TestAC265_UnitPositive_GitHubMatchesPolicyFromAnonymousAndAuthenticatedReads(t *testing.T) {
	for _, tc := range []struct {
		name, token, branch, expected string
		protected                     bool
	}{
		{name: "anonymous absence", branch: "main", expected: "missing"},
		{name: "authenticated partial observation", token: "test-token", branch: "release/next", expected: "observed", protected: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const repoPath = "/repos/example/project"
			branchPath := repoPath + "/branches/" + strings.ReplaceAll(tc.branch, "/", "%2F")
			rulesPath := repoPath + "/rules/branches/" + strings.ReplaceAll(tc.branch, "/", "%2F")
			var requested []string
			transport := testTransport(func(req *http.Request) (*http.Response, error) {
				path := req.URL.EscapedPath()
				requested = append(requested, path)
				wantAuth := ""
				if tc.token != "" {
					wantAuth = "Bearer " + tc.token
				}
				if req.Method != http.MethodGet || req.URL.Host != "api.github.com" || req.Header.Get("Authorization") != wantAuth {
					t.Fatalf("incorrect GitHub method, host, or credentials on %s", path)
				}
				switch path {
				case repoPath:
					return replyHTTP(200, `{"full_name":"example/project","default_branch":"main"}`), nil
				case branchPath:
					if tc.protected {
						return replyHTTP(200, `{"name":"release/next","protected":true}`), nil
					}
					return replyHTTP(200, `{"name":"main","protected":false}`), nil
				case branchPath + "/protection":
					return replyHTTP(404, ""), nil
				case rulesPath:
					if req.URL.Query().Get("page") != "1" || req.URL.Query().Get("per_page") != "100" {
						t.Fatalf("unexpected page query: %s", req.URL.RawQuery)
					}
					if tc.protected {
						return replyHTTP(200, activeRules), nil
					}
					return replyHTTP(200, `[]`), nil
				case repoPath + "/rulesets/42":
					if req.URL.Query().Get("includes_parents") != "true" {
						t.Fatal("ruleset detail must include parent sources")
					}
					return replyHTTP(404, ""), nil
				default:
					t.Fatalf("unexpected path: %s", path)
					return nil, nil
				}
			})
			target := Target{Repository: "example/project"}
			if tc.protected {
				target.Branch = tc.branch
			}
			got, err := InspectGitHub(t.Context(), transport, tc.token, target, []Check{{Context: "build"}})
			if err != nil || got.Target.Branch != tc.branch || len(got.Checks) != 1 || got.Checks[0].Status != tc.expected || got.Complete == tc.protected {
				t.Fatalf("unexpected report: %+v, %v", got, err)
			}
			if tc.protected {
				if len(requested) != 5 || len(got.Bypass) != 1 || got.Bypass[0].Status != "unknown" || got.Bypass[0].Reason != "HTTP 404" {
					t.Fatalf("expected attempted ruleset detail and unknown bypass: %+v", got)
				}
			} else if len(requested) != 4 {
				t.Fatalf("unprotected branch must need no detail requests: %v", requested)
			}
		})
	}
}

func TestUnit_GitHubRejectsInvalidInputBeforeMakingRequests(t *testing.T) {
	app := int64(0)
	for _, tc := range []struct {
		target   Target
		expected []Check
	}{
		{Target{Repository: "https://elsewhere.invalid/project"}, []Check{{Context: "build"}}},
		{Target{Repository: "example/.."}, []Check{{Context: "build"}}},
		{Target{Repository: "example/project", Branch: "hotfix..main"}, []Check{{Context: "build"}}},
		{Target{Repository: "example/project", Branch: "hot fix"}, []Check{{Context: "build"}}},
		{Target{Repository: "example/project", Branch: "release/tag.lock"}, []Check{{Context: "build"}}},
		{Target{Repository: "example/project"}, nil},
		{Target{Repository: "example/project"}, []Check{{Context: " "}}},
		{Target{Repository: "example/project"}, []Check{{Context: "build", AppID: &app}}},
	} {
		transport := testTransport(func(req *http.Request) (*http.Response, error) {
			t.Fatalf("made a request for invalid input: %s", req.URL)
			return nil, nil
		})
		if _, err := InspectGitHub(t.Context(), transport, "", tc.target, tc.expected); err == nil {
			t.Errorf("accepted invalid target or check: %+v", tc)
		}
	}
}

func TestAC265_UnitNegative_GitHubReportsUnreadableResponsesWithoutLeakingTransportErrors(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		transport  testTransport
	}{
		{"timeout", "GitHub request timed out", func(*http.Request) (*http.Response, error) { return nil, context.DeadlineExceeded }},
		{"transport", "GitHub request failed", func(*http.Request) (*http.Response, error) { return nil, errors.New("private transport detail") }},
		{"oversized", "GitHub response exceeded the size limit", func(*http.Request) (*http.Response, error) {
			return replyHTTP(200, strings.Repeat("x", maxBodyBytes+1)), nil
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report, err := InspectGitHub(t.Context(), tc.transport, "", Target{Repository: "example/project"}, []Check{{Context: "build"}})
			if err != nil || len(report.Sources) != 1 || !strings.HasSuffix(report.Sources[0].Reason, tc.want) || report.Checks[0].Status != "unknown" {
				t.Fatalf("unexpected report: %+v, %v", report, err)
			}
		})
	}
}
