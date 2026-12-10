package ciinspection

import "testing"

const activeRules = `[
  {"type":"required_status_checks","ruleset_id":42,"ruleset_source":"example/project","ruleset_source_type":"Repository",
   "parameters":{"required_status_checks":[{"context":"build","integration_id":1234}]}},
  {"type":"pull_request","ruleset_id":42,"ruleset_source":"example/project","ruleset_source_type":"Repository"}
]`

const classicWithCheck = `{
  "url":"https://api.github.com/repos/example/project/branches/main/protection",
  "required_status_checks":{"contexts":["test","legacy"],"checks":[{"context":"test","app_id":4567}]}
}`

func reply(status int, body string) Response {
	return Response{Status: status, Body: []byte(body)}
}

func TestAC265_UnitPositive_ObservesExactCheckFromEitherSourceAndReportsMissing(t *testing.T) {
	buildApp, testApp, wrongApp := int64(1234), int64(4567), int64(4321)
	result := Evaluate([]Check{
		{Context: "build", AppID: &buildApp}, {Context: "test", AppID: &testApp}, {Context: "legacy"},
		{Context: "build", AppID: &wrongApp}, {Context: "Build"}, {Context: "lint"},
	}, PolicyResponses{
		Protected: true, Classic: reply(200, classicWithCheck),
		RulePages: []Response{reply(200, `[]`), reply(200, activeRules)}, RulesComplete: true,
	})
	if !result.Complete || len(result.Checks) != 6 {
		t.Fatalf("expected a complete result for every input: %+v", result)
	}
	for i, want := range []string{"observed", "observed", "observed", "missing", "missing", "missing"} {
		if result.Checks[i].Status != want {
			t.Errorf("check %d: want %s, got %+v", i, want, result.Checks[i])
		}
	}
	for i, want := range []string{"ruleset:Repository:example/project:42", "classic-protection", "classic-protection"} {
		observed := result.Checks[i].Observations
		if len(observed) != 1 || observed[0].Source != want {
			t.Errorf("check %d: want observation from %s, got %+v", i, want, observed)
		}
		if len(observed) == 1 {
			app := observed[0].AppID
			switch i {
			case 0:
				if app == nil || *app != buildApp {
					t.Errorf("expected GitHub integration ID %d, got %v", buildApp, app)
				}
			case 1:
				if app == nil || *app != testApp {
					t.Errorf("expected classic app ID %d, got %v", testApp, app)
				}
			case 2:
				if app != nil {
					t.Error("legacy context should have no app binding")
				}
			}
		}
	}
	result = Evaluate([]Check{{Context: "build"}}, PolicyResponses{
		Classic:   reply(404, `{"message":"Branch protection has been disabled on this repository."}`),
		RulePages: []Response{reply(200, `[]`)}, RulesComplete: true,
	})
	if !result.Complete || result.Sources[0].Status != "absent" || result.Checks[0].Status != "missing" {
		t.Fatalf("confirmed unprotected branch should report a missing requirement: %+v", result)
	}
}

func TestAC265_UnitNegative_IncompletePolicyNeverProvesAbsence(t *testing.T) {
	for _, tc := range []struct {
		name          string
		policy        PolicyResponses
		buildExpected string
	}{
		{"classic unavailable", PolicyResponses{Protected: true, Classic: reply(404, `{"message":"Not Found"}`), RulePages: []Response{reply(200, activeRules)}, RulesComplete: true}, "observed"},
		{"page limit", PolicyResponses{Protected: true, Classic: reply(200, classicWithCheck), RulePages: []Response{reply(200, activeRules)}}, "observed"},
		{"later page denied", PolicyResponses{Protected: true, Classic: reply(200, classicWithCheck), RulePages: []Response{reply(200, activeRules), reply(403, `{}`)}}, "observed"},
		{"bad rules body", PolicyResponses{Protected: true, Classic: reply(200, classicWithCheck), RulePages: []Response{reply(200, `null`)}, RulesComplete: true}, "unknown"},
		{"bad check rule", PolicyResponses{Protected: true, Classic: reply(200, classicWithCheck), RulePages: []Response{reply(200, `[{"type":"required_status_checks"}]`)}, RulesComplete: true}, "unknown"},
		{"bad classic body", PolicyResponses{Protected: true, Classic: reply(200, `{}`), RulePages: []Response{reply(200, activeRules)}, RulesComplete: true}, "observed"},
		{"contradictory branch metadata", PolicyResponses{Classic: reply(404, `{"message":"Not Found"}`), RulePages: []Response{reply(200, activeRules)}, RulesComplete: true}, "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Evaluate([]Check{{Context: "build"}, {Context: "lint"}}, tc.policy)
			if got.Complete || got.Checks[0].Status != tc.buildExpected || got.Checks[1].Status != "unknown" {
				t.Fatalf("incomplete policy must preserve observations without proving absence: %+v", got)
			}
			if got.Sources[0].Reason == "" && got.Sources[1].Reason == "" {
				t.Fatal("an incomplete policy must provide an explanation")
			}
		})
	}
}

func bypassResult(detail Response) Assessment {
	return Evaluate([]Check{{Context: "build"}}, PolicyResponses{
		Protected: true, Classic: reply(404, `{"message":"Not Found"}`),
		RulePages: []Response{reply(200, activeRules)}, RulesComplete: true,
		RulesetDetails: map[int64]Response{42: detail},
	})
}

func TestAC266_UnitPositive_DistinguishesEmptyBypassFromPossibleBypass(t *testing.T) {
	for _, tc := range []struct{ actors, status string }{
		{`[]`, "none-observed"},
		{`[{"actor_type":"Integration","actor_id":4567,"bypass_mode":"pull_request"}]`, "possible"},
		{`[{"actor_type":"Team","actor_id":42}]`, "possible"},
		{`[{"actor_type":"OrganizationAdmin","actor_id":null}]`, "possible"},
		{`[{"actor_type":"DeployKey","actor_id":null,"bypass_mode":"always"}]`, "possible"},
	} {
		detail := reply(200, `{"id":42,"source":"example/project","enforcement":"active","bypass_actors":`+tc.actors+`}`)
		got := bypassResult(detail)
		if len(got.Bypass) != 1 || got.Bypass[0].Status != tc.status || got.Checks[0].Status != "observed" {
			t.Errorf("actors %s: expected %s and an observed requirement, got %+v", tc.actors, tc.status, got)
		}
	}
}

func TestAC266_UnitNegative_UnavailableBypassDoesNotEraseAnObservedCheck(t *testing.T) {
	for _, detail := range []Response{
		{}, reply(403, `{}`),
		reply(200, `{"id":42,"source":"example/project","enforcement":"active"}`),
		reply(200, `{"id":42,"source":"example/project","enforcement":"active","bypass_actors":null}`),
		reply(200, `{"id":42,"source":"example/project","enforcement":"active","bypass_actors":[{}]}`),
		reply(200, `{"id":42,"source":"example/project","enforcement":"active","bypass_actors":[{"actor_type":"Integration","bypass_mode":"pull_request"}]}`),
		reply(200, `{"id":42,"source":"example/project","enforcement":"active","bypass_actors":[{"actor_type":"Unknown","actor_id":1}]}`),
		reply(200, `{"id":42,"source":"example/project","enforcement":"active","bypass_actors":[{"actor_type":"Team","actor_id":0}]}`),
		reply(200, `{"id":42,"source":"example/project","enforcement":"active","bypass_actors":[{"actor_type":"Team","actor_id":42,"bypass_mode":""}]}`),
		reply(200, `{"id":42,"source":"example/project","enforcement":"active","bypass_actors":[{"actor_type":"Team","actor_id":42,"bypass_mode":null}]}`),
		reply(200, `{"id":42,"source":"example/project","enforcement":"active","bypass_actors":[{"actor_type":"DeployKey","actor_id":null,"bypass_mode":"pull_request"}]}`),
		reply(200, `{"id":99,"source":"example/project","enforcement":"active","bypass_actors":[]}`),
	} {
		got := bypassResult(detail)
		if len(got.Bypass) != 1 || got.Bypass[0].Status != "unknown" || got.Bypass[0].Reason == "" || got.Checks[0].Status != "observed" {
			t.Errorf("detail %d %s: expected unknown bypass and an observed requirement, got %+v", detail.Status, detail.Body, got)
		}
	}
}
