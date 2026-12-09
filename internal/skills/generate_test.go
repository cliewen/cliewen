package skills

import (
	"gopkg.in/yaml.v3"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

func TestAC137_UnitPositive_GenerationProducesRoutedStandaloneSkillDirectories(t *testing.T) {
	root := t.TempDir()
	if err := Write(root); err != nil {
		t.Fatal(err)
	}
	drifts, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(drifts) != 0 {
		t.Fatalf("freshly generated skills drifted: %v", drifts)
	}

	for _, file := range mustRender(t) {
		agentPath := filepath.Join(root, ".agents", "skills", filepath.FromSlash(file.relativePath))
		templatePath := filepath.Join(root, "internal", "scaffold", "templates", "skills", filepath.FromSlash(file.relativePath))
		agent, agentErr := os.ReadFile(agentPath)
		if agentErr != nil {
			t.Fatal(agentErr)
		}
		embedded, embeddedErr := os.ReadFile(templatePath)
		if embeddedErr != nil {
			t.Fatal(embeddedErr)
		}
		if string(agent) != string(embedded) {
			t.Fatalf("%s differs between generated output trees", file.relativePath)
		}
		if filepath.Base(file.relativePath) == "skill.md" && !strings.Contains(string(agent), "\ncliewen-skill: true\n") {
			t.Fatalf("%s carries no Cliewen ownership marker", file.relativePath)
		}
	}

	for name, definition := range skillDefinitions {
		entrypoint := mustRenderFile(t, path.Join(name, "skill.md"))
		for _, route := range definition.routes {
			link := "[" + route.heading + "](references/" + route.file + ")"
			if !strings.Contains(entrypoint, route.condition) || !strings.Contains(entrypoint, link) {
				t.Errorf("%s/skill.md does not route %q to %s under its condition", name, route.heading, route.file)
			}
			if strings.Contains(entrypoint, "## "+route.heading+"\n") {
				t.Errorf("%s/skill.md eagerly carries deferred section %q", name, route.heading)
			}
			if content := mustRenderFile(t, path.Join(name, "references", route.file)); !strings.HasPrefix(content, documentHeader("skill-reference", route.heading)+"\n## "+route.heading+"\n") {
				t.Errorf("%s reference %s does not carry routed section %q", name, route.file, route.heading)
			}
		}
	}
}

func TestAC137_UnitNegative_EntrypointAndReferenceDriftIsRejected(t *testing.T) {
	tests := map[string]func(*testing.T, string){
		"changed entrypoint": func(t *testing.T, root string) {
			target := filepath.Join(root, ".agents", "skills", "clue-delta", "skill.md")
			if err := os.WriteFile(target, []byte("edited generated output\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		},
		"missing reference": func(t *testing.T, root string) {
			target := filepath.Join(root, ".agents", "skills", "clue-delta", "references", "review-boundary.md")
			if err := os.Remove(target); err != nil {
				t.Fatal(err)
			}
		},
		"unexpected reference": func(t *testing.T, root string) {
			target := filepath.Join(root, ".agents", "skills", "clue-delta", "references", "manual.md")
			if err := os.WriteFile(target, []byte("not generated\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		},
		"changed reference in template tree": func(t *testing.T, root string) {
			target := filepath.Join(root, "internal", "scaffold", "templates", "skills", "clue-delta", "references", "change-loop.md")
			if err := os.WriteFile(target, []byte("edited generated output\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		},
	}

	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if err := Write(root); err != nil {
				t.Fatal(err)
			}
			mutate(t, root)
			drifts, err := Check(root)
			if err != nil {
				t.Fatal(err)
			}
			if len(drifts) == 0 {
				t.Fatal("expected generated skill drift to be rejected")
			}
			if !strings.Contains(drifts[0].Path, "clue-delta") {
				t.Fatalf("drift did not name the affected skill: %v", drifts)
			}
		})
	}
}

func TestAC147_UnitPositive_EveryLifecycleSkillCarriesSubjectTypedDecisionGuidance(t *testing.T) {
	for name := range skillDefinitions {
		content := mustRenderFile(t, path.Join(name, "references", "decision-records.md"))
		for _, want := range []string{"future-shaping choice", "ADR for software or corpus architecture", "PDR for how the project", "IDR for implementation", "timeless and compact"} {
			if !strings.Contains(content, want) {
				t.Errorf("%s decision guidance is missing %q", name, want)
			}
		}
	}
}

func TestAC147_UnitNegative_GeneratedSkillsOmitLegacyDecisionRouting(t *testing.T) {
	for name := range skillDefinitions {
		content := mustRenderFile(t, path.Join(name, "references", "decision-records.md"))
		for _, legacy := range []string{"Route every decision by reversal cost", "docs/decisions/log.md"} {
			if strings.Contains(content, legacy) {
				t.Errorf("%s decision guidance retains legacy contract %q", name, legacy)
			}
		}
	}
}

func TestAC184_UnitPositive_PlanHealthChecksPauseInvalidWorkAndReserveDecisionRecords(t *testing.T) {
	planning := mustRenderFile(t, "clue-plan/references/planning-workflow.md")
	for _, want := range []string{
		"requires a declared revision and human direction",
		"not automatically a decision record",
		"only when the selected course is a future-shaping choice",
	} {
		if !strings.Contains(planning, want) {
			t.Errorf("clue-plan planning workflow is missing %q", want)
		}
	}

	delta := mustRenderFile(t, "clue-delta/references/change-loop.md")
	for _, want := range []string{
		"Before starting or resuming work for a milestone",
		"Repeat the assessment when new evidence challenges the campaign",
		"A passing assessment needs no record",
		"pause affected work for human direction",
		"record it only when the selected course is future-shaping",
	} {
		if !strings.Contains(delta, want) {
			t.Errorf("clue-delta change loop is missing %q", want)
		}
	}
}

func TestAC184_UnitNegative_PlanHealthGuidanceDoesNotTurnPassingChecksOrAllReplansIntoRecords(t *testing.T) {
	planning := mustRenderFile(t, "clue-plan/references/planning-workflow.md")
	for _, retired := range []string{
		"requires human acceptance and a decision record",
		"a correctly typed decision record backs it",
	} {
		if strings.Contains(planning, retired) {
			t.Errorf("clue-plan planning workflow retains %q", retired)
		}
	}

	delta := mustRenderFile(t, "clue-delta/references/change-loop.md")
	if strings.Contains(delta, "the human answer becomes a decision record") {
		t.Error("clue-delta turns every human answer into a decision record")
	}
}

func TestAC251_UnitPositive_LocalAllocationProceedsOnAReadRemoteAndSaysSo(t *testing.T) {
	delta := mustRenderFile(t, "clue-delta/references/change-loop.md")
	for _, want := range []string{
		"git ls-remote --heads origin",
		"any `ch-*` branch other than your own, merged or not",
		"a `clue/id-allocator` branch, whose existence is enough because the listing shows no claims",
		"serialize allocation on the integration branch",
		"state in the change proposal that allocation was local, what you read",
		"`clue id coordinate` comes before a second contributor starts",
		"never present it as proof that you are alone",
	} {
		if !strings.Contains(delta, want) {
			t.Errorf("change loop is missing %q", want)
		}
	}
}

func TestAC251_UnitNegative_LocalAllocationStillStopsForAnotherContributorOrAnUnreadableRemote(t *testing.T) {
	delta := mustRenderFile(t, "clue-delta/references/change-loop.md")
	for _, want := range []string{
		"Where another contributor's branch or the allocator branch exists, or the remote cannot be read, stop",
		"which ends the question",
	} {
		if !strings.Contains(delta, want) {
			t.Errorf("change loop is missing %q", want)
		}
	}
	if strings.Contains(delta, "stop and either serialize allocation on the integration branch") {
		t.Error("the change loop still tells the agent to stop unconditionally at the local-allocation warning")
	}
}

func TestAC186_UnitPositive_GeneratedGuidanceExplainsNextAndReversalCostLifecycle(t *testing.T) {
	durable := mustRenderFile(t, "clue-delta/references/durable-work-state.md")
	for _, want := range []string{
		"run `clue next` before proposing work",
		"active plan",
		"draft plans as proposed rather than actionable",
		"check that the plan still holds",
	} {
		if !strings.Contains(durable, want) {
			t.Errorf("durable-work guidance is missing %q", want)
		}
	}
	intent := mustRenderFile(t, "clue-delta/references/intent-model.md")
	for _, want := range []string{
		"Agent-drafted intent is `status: draft` with `provenance: inferred`",
		"low explicitly permits deferral",
		"Once a human verifies the meaning, remove `reversal-cost`",
	} {
		if !strings.Contains(intent, want) {
			t.Errorf("intent-model guidance is missing %q", want)
		}
	}
}

func TestAC186_UnitNegative_GeneratedGuidanceDoesNotTreatDraftPlansAsActionable(t *testing.T) {
	durable := mustRenderFile(t, "clue-delta/references/durable-work-state.md")
	if strings.Contains(durable, "start the first milestone in a draft plan") {
		t.Error("durable-work guidance treats draft plans as actionable")
	}
}

func TestAC200_UnitPositive_ChallengeRuleReachesPlanningAndProposal(t *testing.T) {
	for _, path := range []string{
		"clue-plan/references/challenge-commitments.md",
		"clue-delta/references/challenge-commitments.md",
	} {
		content := mustRenderFile(t, path)
		for _, want := range []string{
			"the assumption most likely to undermine the work",
			"a credible alternative course",
			"the cheapest useful test",
			"the result that would stop or revise the work",
			"met every criterion and still failed the person the work is for",
			"proceed without a challenge and without a note explaining its absence",
		} {
			if !strings.Contains(content, want) {
				t.Errorf("%s is missing %q", path, want)
			}
		}
	}
}

func TestAC200_UnitNegative_ChallengeRuleStaysProportional(t *testing.T) {
	content := mustRenderFile(t, "clue-plan/references/challenge-commitments.md")
	if strings.Contains(content, "a prototype is required") {
		t.Error("challenge-commitments guidance drops its proportionality limit")
	}
	if !strings.Contains(content, "No prototype is ever universally required") {
		t.Error("challenge-commitments guidance is missing its proportionality limit")
	}
}

func TestAC201_UnitPositive_GuidanceCaptureHasAnEligibilityBarAndAnExistingHome(t *testing.T) {
	for _, path := range []string{
		"clue-delta/references/durable-work-state.md",
		"clue-extract/references/durable-work-state.md",
		"clue-upgrade/references/durable-work-state.md",
		"clue-verify/references/durable-work-state.md",
	} {
		content := mustRenderFile(t, path)
		for _, want := range []string{
			"earns capture only past an eligibility bar",
			"plausibly recurring",
			"capability-specific discovery goes into that capability's own `design.md`",
			"the repository's own contributor or operational guidance",
			"trigger, prerequisites, procedure, expected result, and recovery",
			"scoped to what was actually seen",
		} {
			if !strings.Contains(content, want) {
				t.Errorf("%s guidance-capture text is missing %q", path, want)
			}
		}
	}
}

func TestAC201_UnitNegative_GuidanceCaptureDoesNotSkipTheEligibilityBar(t *testing.T) {
	content := mustRenderFile(t, "clue-delta/references/durable-work-state.md")
	if strings.Contains(content, "any discovery worth writing down") {
		t.Error("guidance-capture text drops its eligibility bar")
	}
	if !strings.Contains(content, "is not eligible") {
		t.Error("guidance-capture text is missing its eligibility exclusion")
	}
}

func TestAC146_UnitPositive_ExtractionClassifiesDecisionsAndInventoriesLegacyRows(t *testing.T) {
	target := mustRenderFile(t, "clue-extract/references/target-contract.md")
	mapping := mustRenderFile(t, "clue-extract/mappings/madr.md")
	for _, want := range []string{"decisions route by subject", "ADR for architecture", "PDR for project/process", "IDR for implementation", "legacy decision log", "never guesses or silently drops"} {
		if !strings.Contains(target, want) {
			t.Errorf("extraction target contract is missing %q", want)
		}
	}
	for _, want := range []string{"decision's subject", "ADR-xxx", "PDR-xxx", "IDR-xxx", "legacy decision log table", "never infer one mechanically"} {
		if !strings.Contains(mapping, want) {
			t.Errorf("MADR mapping is missing %q", want)
		}
	}
}

func TestAC146_UnitNegative_ExtractionDoesNotGuessOrRouteEveryRecordToADR(t *testing.T) {
	target := mustRenderFile(t, "clue-extract/references/target-contract.md")
	mapping := mustRenderFile(t, "clue-extract/mappings/madr.md")
	for _, legacy := range []string{"their ADR/PDR record type is already the high-cost route", "the number becomes the `ADR-xxx` ID"} {
		if strings.Contains(target, legacy) || strings.Contains(mapping, legacy) {
			t.Errorf("extraction retains legacy routing %q", legacy)
		}
	}
}

func TestSanity_EveryMappingSourceHasAGeneratedCounterpart(t *testing.T) {
	mappingsDir := filepath.Join("source", "resources", "clue-extract", "mappings")

	rendered := map[string]bool{}
	for _, file := range mustRender(t) {
		rendered[file.relativePath] = true
	}

	found := 0
	err := filepath.WalkDir(mappingsDir, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		found++
		rel, relErr := filepath.Rel(mappingsDir, filePath)
		if relErr != nil {
			return relErr
		}
		want := path.Join("clue-extract", "mappings", filepath.ToSlash(rel))
		if !rendered[want] {
			t.Errorf("mapping source %s has no generated counterpart %s", filepath.ToSlash(rel), want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found == 0 {
		t.Fatal("no mapping sources found under source/resources/clue-extract/mappings")
	}
}

func TestSanity_CommittedSkillsMatchCanonicalSources(t *testing.T) {
	root := filepath.Join("..", "..")
	drifts, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, drift := range drifts {
		t.Error(drift)
	}
}

// Sanity (G-023): this repository mirrors each generated skill into
// .claude/skills as a directory of symlinks, because Claude Code on a
// case-sensitive filesystem lists a skill only through SKILL.md. Each mirror
// links SKILL.md to the generated skill.md and every other entry to its
// generated counterpart, so the mirror holds no copy that could drift.
func TestSanity_ClaudeMirrorLinksEveryGeneratedSkill(t *testing.T) {
	root := filepath.Join("..", "..")
	skills := filepath.Join(root, ".agents", "skills")
	mirror := filepath.Join(root, ".claude", "skills")
	if info, err := os.Lstat(mirror); err != nil || !info.IsDir() {
		t.Fatalf(".claude/skills must be a directory of per-skill mirrors, not a symlink or missing: %v", err)
	}
	for _, name := range skillNames {
		entries, err := os.ReadDir(filepath.Join(skills, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			link := entry.Name()
			if link == "skill.md" {
				link = "SKILL.md"
			}
			linkPath := filepath.Join(mirror, name, link)
			target, err := os.Readlink(linkPath)
			if err != nil {
				t.Errorf(".claude/skills/%s/%s is not a symlink: %v", name, link, err)
				continue
			}
			want := path.Join("..", "..", "..", ".agents", "skills", name, entry.Name())
			if filepath.ToSlash(target) != want {
				t.Errorf(".claude/skills/%s/%s points at %s, want %s", name, link, target, want)
			}
		}
		// Inspect stored spelling: Lstat("skill.md") also finds SKILL.md on
		// Windows, where that is the correct sole entry, not a duplicate.
		mirrorEntries, err := os.ReadDir(filepath.Join(mirror, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range mirrorEntries {
			if entry.Name() == "skill.md" {
				t.Errorf(".claude/skills/%s carries a lower-case skill.md beside SKILL.md", name)
			}
		}
	}
	entries, err := os.ReadDir(mirror)
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, name := range skillNames {
		known[name] = true
	}
	for _, entry := range entries {
		if !known[entry.Name()] {
			t.Errorf(".claude/skills/%s mirrors no generated skill", entry.Name())
		}
	}
}

func TestSanity_EveryManagedSkillAppearsInBothRoutingHubs(t *testing.T) {
	for _, hub := range []string{
		filepath.Join("..", "..", "AGENTS.md"),
		filepath.Join("..", "scaffold", "templates", "AGENTS.md"),
	} {
		content, err := os.ReadFile(hub)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range skillNames {
			row := "| [`" + name + "`](.agents/skills/" + name + "/skill.md) |"
			if !strings.Contains(string(content), row) {
				t.Errorf("%s is missing managed skill row %q", filepath.ToSlash(hub), name)
			}
		}
	}
}

func TestSanity_RoutedSkillSectionsUseLocalReferencePointers(t *testing.T) {
	verify := mustRenderFile(t, "clue-verify/references/verification-checklist.md")
	for _, want := range []string{
		"under [Change routing](change-scope-and-tiers.md)",
		"satisfy the [Review boundary](review-boundary.md)",
	} {
		if !strings.Contains(verify, want) {
			t.Errorf("clue-verify verification reference does not carry accurate local pointer %q", want)
		}
	}

	extract := mustRenderFile(t, "clue-extract/references/source-mappings.md")
	for _, want := range []string{"[openspec.md](../mappings/openspec.md)", "[madr.md](../mappings/madr.md)"} {
		if !strings.Contains(extract, want) {
			t.Errorf("clue-extract source mapping reference does not resolve local mapping %q", want)
		}
	}
}

func TestSanity_SpecFirstPauseReportsProposalAndImplementationStatus(t *testing.T) {
	delta := mustRenderSkill(t, "clue-delta/skill.md")
	for _, want := range []string{
		"report briefly what the proposal says and what implementation involves",
		"ask whether implementation should begin — the proposal is already committed, and pushed and visible on the draft PR where the change is published",
	} {
		if !strings.Contains(delta, want) {
			t.Errorf("clue-delta/skill.md does not carry complete spec-first pause instruction %q", want)
		}
	}
}

// AC-250 is an extraction-guidance criterion: what it promises is that the
// canonical clue-extract skill instructs criterion-level phasing, so the
// rendered skill text is its evidence. The mechanism that guidance relies on
// is proven separately against the validator — AC-045 for the Human class and
// AC-046 for per-criterion @draft, both in internal/corpus.
func TestAC250_UnitPositive_ExtractionSupportsCriterionLevelPhasing(t *testing.T) {
	extract := mustRenderSkill(t, "clue-extract/skill.md")
	for _, want := range []string{
		"Whole-file draft phasing remains available",
		"tag each genuinely not-yet-proven criterion `@draft`",
		"`Test-type: Human` criterion is proven by the human's observation recorded in the change proposal's `## Human evidence` section",
		"exported executable evidence",
		"A capability is therefore not the smallest activation unit",
	} {
		if !strings.Contains(extract, want) {
			t.Errorf("clue-extract/skill.md does not carry criterion-level phasing rule %q", want)
		}
	}
}

func TestAC210_UnitPositive_GeneratedUpgradeSkillRoutesAHumanAuthorizedCoordinatedUpgradeAsDirectWork(t *testing.T) {
	upgrade := mustRenderSkill(t, "clue-upgrade/skill.md")
	for _, want := range []string{
		"Run `clue latest`",
		"`### Migration` section",
		"ask the human whether to upgrade now or later",
		"Do nothing to the repository until they explicitly choose now",
		"**An upgrade is direct work.**",
		"Recommend `Recommended route: direct`",
		"needs no CH identity, workspace, plan declaration, digest, or mandatory agentic review",
		"How many files the migration rewrites, and whether corpus or skill paths are among them, never makes the route tracked",
		"Escalate only on a semantic discovery",
		"recommend the tracked route for that decision on its own terms",
		"make the repository green and create a branch",
		"resolve every finding and notice — including those no command may repair — except the explicitly non-blocking `MIG-009` competing-wall notice",
		"reconcile that job by hand after applying",
		"Never merge it",
	} {
		if !strings.Contains(upgrade, want) {
			t.Errorf("clue-upgrade/skill.md does not carry upgrade boundary %q", want)
		}
	}
}

func TestAC210_UnitNegative_GeneratedUpgradeSkillDoesNotInventAPlatformRouteSelfAuthorizeOrBindDirectWorkToTheTrackedRouteBoundary(t *testing.T) {
	upgrade := mustRenderSkill(t, "clue-upgrade/skill.md")
	for _, forbidden := range []string{
		"curl -fsSL https://cliewen.dev/install.sh | sh",
		"irm https://cliewen.dev/install.ps1 | iex",
		"automatically upgrade",
		"merge the pull request",
		"mark the upgrade's pull request ready under the review boundary",
	} {
		if strings.Contains(upgrade, forbidden) {
			t.Errorf("clue-upgrade/skill.md exceeds its route and authority boundary with %q", forbidden)
		}
	}
}

// The upgrade skill's router must reach its workflow — where the route is
// stated — before the generic tier text, or the agent recommends a route from
// text that cannot know the contract change already happened upstream.
func TestAC210_UnitNegative_UpgradeRouterDoesNotSendTheAgentToGenericTiersForItsRoute(t *testing.T) {
	upgrade := mustRenderSkill(t, "clue-upgrade/skill.md")
	workflow := strings.Index(upgrade, "references/upgrade-workflow.md")
	tiers := strings.Index(upgrade, "references/change-scope-and-tiers.md")
	if workflow < 0 || tiers < 0 {
		t.Fatalf("clue-upgrade/skill.md does not route both the upgrade workflow and change routing")
	}
	if workflow > tiers {
		t.Errorf("clue-upgrade/skill.md routes generic change routing before its own workflow, so the route is decided without it")
	}
	if strings.Contains(upgrade, "before recommending its route") {
		t.Errorf("clue-upgrade/skill.md still sends the agent to the generic tier text to recommend the upgrade's route")
	}
}

func TestAC148_UnitPositive_GeneratedUpgradeSkillPreviewsCarrierDriftBeforeAuthorization(t *testing.T) {
	upgrade := mustRenderSkill(t, "clue-upgrade/skill.md")
	latest := strings.Index(upgrade, "Run `clue latest`")
	preview := strings.Index(upgrade, "run `clue migrate` without `--apply` as a preview")
	approval := strings.Index(upgrade, "ask the human whether to upgrade now or later")
	if latest < 0 || preview < 0 || approval < 0 {
		t.Fatalf("clue-upgrade/skill.md does not carry the release, preview, and authorization sequence")
	}
	if !(latest < preview && preview < approval) {
		t.Fatalf("clue-upgrade/skill.md does not preview repository state after availability and before authorization")
	}
	for _, want := range []string{
		"even when `clue latest` says the installed release is the newest",
		"checks whether this repository's managed carriers match the installed binary",
		"the preview reports no changes, no findings, and no notices",
		"use the already reviewed `clue migrate` preview",
	} {
		if !strings.Contains(upgrade, want) {
			t.Errorf("clue-upgrade/skill.md does not carry carrier-drift preview rule %q", want)
		}
	}
}

func TestAC148_UnitNegative_GeneratedUpgradeSkillDoesNotConflateReleaseAvailabilityWithCarrierCurrency(t *testing.T) {
	upgrade := mustRenderSkill(t, "clue-upgrade/skill.md")
	for _, forbidden := range []string{
		"If no newer release is available, stop",
		"call the repository current because `clue latest` says the installed release is the newest",
		"Ask the human whether to upgrade now or later before running `clue migrate`",
	} {
		if strings.Contains(upgrade, forbidden) {
			t.Errorf("clue-upgrade/skill.md still conflates release availability with carrier currency through %q", forbidden)
		}
	}
}

func TestAC149_UnitPositive_GeneratedUpgradeSkillPreviewsCarriersWhenReleaseAvailabilityIsUnknown(t *testing.T) {
	upgrade := mustRenderSkill(t, "clue-upgrade/skill.md")
	latest := strings.Index(upgrade, "Run `clue latest`")
	preview := strings.Index(upgrade, "Regardless of whether `clue latest` could reach the release list")
	unknown := strings.Index(upgrade, "release freshness is unknown")
	stop := strings.Index(upgrade, "stop without calling the repository current or asking whether to upgrade")
	approval := strings.Index(upgrade, "When a newer release or carrier drift is known, ask the human whether to upgrade now or later")
	if latest < 0 || preview < 0 || unknown < 0 || stop < 0 || approval < 0 {
		t.Fatalf("clue-upgrade/skill.md does not carry the offline preview and reporting boundaries")
	}
	if !(latest < preview && preview < unknown && unknown < stop && stop < approval) {
		t.Fatalf("clue-upgrade/skill.md does not preserve the offline preview and authorization sequence")
	}
	for _, want := range []string{
		"continue to the next step",
		"needs no network access",
		"Call the repository current only when the release list was reachable and reported no newer release",
		"the installed release is the target for the carrier repair; do not invent a newer release",
	} {
		if !strings.Contains(upgrade, want) {
			t.Errorf("clue-upgrade/skill.md does not carry offline preview rule %q", want)
		}
	}
}

func TestAC149_UnitNegative_GeneratedUpgradeSkillDoesNotTreatAnUnavailableReleaseListAsCurrentOrAnUpgradeTarget(t *testing.T) {
	upgrade := mustRenderSkill(t, "clue-upgrade/skill.md")
	for _, forbidden := range []string{
		"If the release list cannot be reached, explain that Cliewen cannot tell and stop",
		"If the release list is unavailable and the preview is clean, call the repository current",
		"If the release list is unavailable and the preview is clean, ask the human whether to upgrade",
		"the installed release is the target for the carrier repair; invent a newer release",
	} {
		if strings.Contains(upgrade, forbidden) {
			t.Errorf("clue-upgrade/skill.md conflates unknown release availability with local carrier state through %q", forbidden)
		}
	}
}

func TestAC250_UnitNegative_ExtractionRejectsCapabilityOnlyPhasing(t *testing.T) {
	extract := mustRenderSkill(t, "clue-extract/skill.md")
	for _, stale := range []string{
		"Activation is per criteria file, not per criterion",
		"a capability is the smallest unit a phasing change can take",
		"Every active acceptance criterion has positive and negative tests, or its capability honestly stays `draft`",
	} {
		if strings.Contains(extract, stale) {
			t.Errorf("clue-extract/skill.md still carries capability-only phasing rule %q", stale)
		}
	}
}

func TestAC055_UnitPositive_AnalysisQualifiesEnvironmentAndPopulationEvidence(t *testing.T) {
	analysis := mustRenderSkill(t, "clue-analysis/skill.md")
	for _, want := range []string{
		"either a clean disposable environment or a prepared environment",
		"A clean result supports onboarding reproducibility only when it has no local prerequisites",
		"any local prerequisite, documented or not, makes the result prepared",
		"A prepared result names its prerequisites and establishes only what that prepared environment demonstrated",
		"versioned corpus and population, eligibility rules, exclusions and their reasons, sampling or repetition method, uncertainty",
		"deterministic-versus-quality boundary",
		"Do not turn an environment-sensitive quality claim into a deterministic acceptance criterion",
		"name the governance or process changes it introduces",
		"do not describe scaffolding as neutral",
	} {
		if !strings.Contains(analysis, want) {
			t.Errorf("clue-analysis/skill.md does not qualify analysis evidence with %q", want)
		}
	}
}

// The negative direction rejects the weaker forms this obligation can decay
// into, not invented opposites: an unqualified skill never claims that a
// percentage needs no population, it simply stops asking for one. Each string
// below is text the skill would carry again if the rule were relaxed.
func TestAC055_UnitNegative_AnalysisRejectsUnqualifiedEvidenceClaims(t *testing.T) {
	analysis := mustRenderSkill(t, "clue-analysis/skill.md")
	for _, stale := range []string{
		// The pre-CH-080 order, in which investigation begins straight after
		// the evidence boundary with no population or adoption qualification.
		"says otherwise.\n3. Run a **spike**",
		// A prerequisite that only counts when it is undocumented.
		"no unstated local prerequisites",
		"any undocumented local prerequisite",
		// A population claim untied to the corpus version it was drawn from.
		"versioned population, eligibility rules, exclusions and their reasons",
	} {
		if strings.Contains(analysis, stale) {
			t.Errorf("clue-analysis/skill.md still permits unqualified analysis evidence claim %q", stale)
		}
	}
}

func TestAC056_UnitPositive_ExtractionRehearsesBeforeMutation(t *testing.T) {
	extract := mustRenderSkill(t, "clue-extract/skill.md")
	for _, want := range []string{
		"mandatory report-only pass",
		"under `/changes/<CH-xxx-slug>/`",
		"do not change the target source corpus, Cliewen `/docs` corpus, tests, routing, or hosted state",
		"source formats and entry points, proposed artifact mappings, preserved and minted IDs, confidence and reversal cost, test-purpose work, instruction conflicts, planned deletions, and named plan doors",
		"An unresolved conflict becomes an `open-questions.md` entry and stops before mutation",
		"Only explicit human direction begins the existing tracked extraction change's mutate phase",
		"digests the rehearsal into the durable extraction report under `/docs/analysis`",
	} {
		if !strings.Contains(extract, want) {
			t.Errorf("clue-extract/skill.md does not require report-only rehearsal detail %q", want)
		}
	}
}

func TestAC061_UnitPositive_ExtractionPreservesAndMintsExtendedCriterionIDs(t *testing.T) {
	extract := mustRenderSkill(t, "clue-extract/skill.md")
	for _, want := range []string{
		"keep source IDs verbatim",
		"one or more uppercase alphanumeric segments joined by single hyphens",
		"a lowercase letter suffix after its numeric portion",
		"the next numeric slot after the maximum numeric component already declared",
		"ignoring letter suffixes for the maximum",
		"an empty namespace starts at one",
		"the same source state always mints the same IDs",
		"preserved and minted mapping",
	} {
		if !strings.Contains(extract, want) {
			t.Errorf("clue-extract/skill.md does not carry extended-ID rule %q", want)
		}
	}
}

func TestAC061_UnitNegative_ExtractionRejectsIDRenumberingAndAdHocMinting(t *testing.T) {
	extract := mustRenderSkill(t, "clue-extract/skill.md")
	for _, stale := range []string{
		"renumber source IDs to fit the default AC grammar",
		"mint IDs in arbitrary order",
		"choose a fresh ID independently for each extraction run",
	} {
		if strings.Contains(extract, stale) {
			t.Errorf("clue-extract/skill.md carries an unstable extended-ID rule %q", stale)
		}
	}
}

// The negative direction rejects the pre-CH-081 shape this obligation decays
// back into, not invented opposites: a skill that permits mutation first never
// says so, it simply stops naming the checkpoint and describes the extraction
// report as a record written about work already done. Each string below is
// text the skill carried before the checkpoint existed.
func TestAC056_UnitNegative_ExtractionRejectsMutationBeforeRehearsal(t *testing.T) {
	extract := mustRenderSkill(t, "clue-extract/skill.md")
	for _, stale := range []string{
		// The apply list without the rehearsal section.
		"Apply the **Decision records**, **Repository-local conventions**, and **Review boundary** below.",
		// The durable report as a free-standing record rather than the
		// mutate phase's digest of the rehearsal.
		"`/docs/analysis`:** Record what was found",
	} {
		if strings.Contains(extract, stale) {
			t.Errorf("clue-extract/skill.md permits mutation before rehearsal through %q", stale)
		}
	}
}

func TestSanity_MethodologyContractChangesMoveEveryLiveCarrierTogether(t *testing.T) {
	for _, name := range skillNames {
		content := mustRenderSkill(t, name+"/skill.md")
		for _, want := range []string{
			"A decision that changes a methodology contract inventories every live carrier",
			"updates that complete inventory in the same change",
			"Historical analyses, completed plans, and changelog entries remain pinned history",
			"that general obligation remains agent-enforced",
		} {
			if !strings.Contains(content, want) {
				t.Errorf("%s does not carry same-change methodology-carrier rule %q", name, want)
			}
		}
	}
}

func TestSanity_VerifyRecognizesTheCompleteEvidenceContract(t *testing.T) {
	verify := mustRenderSkill(t, "clue-verify/skill.md")
	for _, want := range []string{
		"exported executable evidence",
		"positive/negative direction",
		"`(single-direction)`",
		"a genuine `Human` criterion is proven by its change proposal's `## Human evidence` section",
		"an individual not-yet-proven criterion carries `@draft`",
		"an unannotated legacy criterion has its one supported reference",
	} {
		if !strings.Contains(verify, want) {
			t.Errorf("clue-verify/skill.md does not recognize evidence-model case %q", want)
		}
	}
	for _, stale := range []string{
		"Every active acceptance criterion has positive and negative tests",
		"its capability honestly stays `draft`",
	} {
		if strings.Contains(verify, stale) {
			t.Errorf("clue-verify/skill.md still carries stale evidence-model rule %q", stale)
		}
	}
}

func TestAC058_UnitPositive_GeneratedSkillsStatePerExecutableJVMContract(t *testing.T) {
	rendered := map[string]string{}
	for _, name := range skillNames {
		rendered[name+"/skill.md"] = mustRenderSkill(t, name+"/skill.md")
	}
	required := map[string][]string{
		"clue-delta/skill.md":   {"Evidence workflow", "references/evidence-workflow.md"},
		"clue-extract/skill.md": {"Evidence workflow", "references/evidence-workflow.md"},
		"clue-verify/skill.md":  {"Evidence workflow", "references/evidence-workflow.md"},
	}
	workflow, err := os.ReadFile("source/shared/evidence-workflow.md.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"one canonical AC identity, one proof type and one direction", "never its enclosing suite, class, module or assembly", "Ordinary proximity comments are not evidence", "Native and fallback metadata must agree", "Diagnose unsupported or ambiguous AC metadata"} {
		if !strings.Contains(string(workflow), want) {
			t.Errorf("shared evidence workflow omits %q", want)
		}
	}

	for name, fragments := range required {
		for _, fragment := range fragments {
			if !strings.Contains(rendered[name], fragment) {
				t.Errorf("%s does not carry per-executable JVM rule %q", name, fragment)
			}
		}
	}
}

func TestAC058_UnitNegative_GeneratedSkillsRejectTheObsoleteJVMCarrier(t *testing.T) {
	for _, name := range skillNames {
		content := mustRenderSkill(t, name+"/skill.md")
		for _, stale := range []string{
			"install an ArchUnit or equivalent rule enforcing one purpose tag per test",
			"`clue` only harvests at file level",
			"JVM test files use JUnit tags harvested at file level",
		} {
			if strings.Contains(content, stale) {
				t.Errorf("%s still carries obsolete JVM evidence rule %q", name, stale)
			}
		}
	}
}

func TestUnit_ReviewBoundaryRequiresExactHostedHandoff(t *testing.T) {
	rendered := map[string]string{}
	for _, name := range skillNames {
		rendered[name+"/skill.md"] = mustRenderSkill(t, name+"/skill.md")
	}

	for _, name := range []string{"clue-delta/skill.md", "clue-extract/skill.md", "clue-verify/skill.md"} {
		content := rendered[name]
		for _, want := range []string{
			"authorization and protected-integration boundary",
			"not a demand for duplicate human code review",
			"only a human-controlled PR merge accepts it",
			"A PR alone displays hosted CI but does not enforce it",
			"branch protection makes its required status check a merge precondition",
			"commit every intended edit",
			"`git status --porcelain` to be empty",
			"head branch and SHA equal the current local branch and `HEAD`",
			"If either side differs",
			"Push is durability, never a signal",
			"Every working turn that changed anything ends by committing and pushing the change branch",
			"The PR exists from first publication and starts as a draft",
			"Marking the PR ready for review is the explicit act that claims a candidate",
			"A substantive edit to a ready PR returns it to draft",
			"Stopping anywhere else is ordinary, not an exception",
			"say where the work stands rather than that a ready PR exists",
			"Review fixes stay on the same branch and PR and repeat the complete updater handoff",
		} {
			if !strings.Contains(content, want) {
				t.Errorf("%s does not contain review-handoff rule %q", name, want)
			}
		}
	}

	verify := rendered["clue-verify/skill.md"]
	for _, want := range []string{
		"Every intended edit, including each review fix, is committed and `git status --porcelain` is empty",
		"Where the change is published, every working turn on this change that changed anything ended by pushing the change branch",
		"the PR existed as a draft from first publication rather than appearing only at readiness",
		"When the PR is marked ready, the current branch is its head branch",
		"reported verification ran against that commit",
	} {
		if !strings.Contains(verify, want) {
			t.Errorf("clue-verify/skill.md does not contain hosted verification item %q", want)
		}
	}
}

func TestAC040_ReviewResultsAreDurableAndCommitBound(t *testing.T) {
	for _, name := range []string{"clue-delta", "clue-extract", "clue-verify"} {
		content := mustRenderSkill(t, name+"/skill.md")
		for _, want := range []string{
			"Every review of an existing hosted PR is bound to its observed head SHA",
			"A clean result applies only to that commit; every substantive edit invalidates it",
			"publish the finding there and leave it unresolved until a hosted commit contains the reviewed repair",
		} {
			if !strings.Contains(content, want) {
				t.Errorf("%s does not carry durable review state %q", name, want)
			}
		}
	}
}

func TestAC040_ReviewWithoutResolvableHostStateFailsOpenly(t *testing.T) {
	verify := mustRenderSkill(t, "clue-verify/skill.md")
	for _, want := range []string{
		"If the reviewer cannot publish a resolvable finding, report the PR as not merge-ready",
		"never claim a chat-only finding has equivalent protection",
		"the isolated reviewer itself remains read-only",
	} {
		if !strings.Contains(verify, want) {
			t.Errorf("clue-verify/skill.md does not expose the unenforced-review fallback %q", want)
		}
	}
}

func TestAC132_UnitPositive_AnyEditorOwnsTheExactFastForwardHandoff(t *testing.T) {
	for _, name := range []string{"clue-delta", "clue-extract", "clue-verify"} {
		content := mustRenderSkill(t, name+"/skill.md")
		for _, want := range []string{
			"Any agent that edits an existing PR becomes the updater for that turn",
			"record its hosted head",
			"push only normal fast-forward updates, never force",
			"When accepted `main` advances while the change is open, incorporate it by merging `main` into the change branch with a normal push, never by rewriting hosted history",
			"Resolve satisfied review conversations only after the hosted head contains their reviewed repair",
			"the agent may review or help update an existing PR under the handoff above",
		} {
			if !strings.Contains(content, want) {
				t.Errorf("%s does not carry the exact updater handoff %q", name, want)
			}
		}
	}
}

// AC-041 was retired because its handoff put the push after the clean review
// and made incorporating `main` conditional on publication. Both readings are
// still natural to write, and nothing else would notice them returning: the
// generated skill directory is the whole carrier.
func TestAC132_UnitNegative_CarriersDoNotRestoreTheRetiredHandoffOrdering(t *testing.T) {
	for _, name := range skillNames {
		content := mustRenderSkill(t, name+"/skill.md")
		for _, retired := range []string{
			"obtains a clean review of the repaired commit, pushes without force",
			"before publishing, recheck that head",
			"After a PR is published, incorporate a newer accepted `main`",
			"Rebasing an unpublished local branch before its first publication remains allowed",
			"never as a draft",
			`local stopping point such as "commit only"`,
		} {
			if strings.Contains(content, retired) {
				t.Errorf("%s restored the retired handoff ordering %q", name, retired)
			}
		}
	}
}

func TestAC132_UnitPositive_ConcurrentOrClosedPRStateFailsSafely(t *testing.T) {
	verify := mustRenderSkill(t, "clue-verify/skill.md")
	for _, want := range []string{
		"If the head changed underneath the turn or a push is rejected as non-fast-forward",
		"fetch and reconcile without overwriting remote work",
		"A repair pushed to a ready PR returns it to draft until the repaired head has its own verification and clean review pass",
		"If the PR merged or closed, stop without pushing — the one case where a turn ends unpushed",
	} {
		if !strings.Contains(verify, want) {
			t.Errorf("clue-verify/skill.md does not fail safely on contested PR state %q", want)
		}
	}
}

func TestUnit_OptionalDocumentationKeepsRequiredRecords(t *testing.T) {
	delta := mustRenderSkill(t, "clue-delta/skill.md")
	for _, rule := range []string{
		"Follow required corpus records, decision rules, evidence and repository conventions even when an optional feature is off",
		"Where the repository requires Humanizer, follow its rule",
		"Required release notes still go to the mandated destination",
		"Its diagnostics and settings do not replace `clue validate`",
	} {
		if !strings.Contains(delta, rule) {
			t.Errorf("tracked workflow is missing %q", rule)
		}
	}
}

func TestUnit_OptionalPlanningKeepsTheHumanPause(t *testing.T) {
	delta := mustRenderSkill(t, "clue-delta/skill.md")
	for _, rule := range []string{
		"Use `clue context` and the required repository guidance for governing material",
		"A low score alone is advisory",
		"record the question and pause until answered even when optional readiness or context selection is off",
		"Routine work can proceed with its ordinary context and checks",
	} {
		if !strings.Contains(delta, rule) {
			t.Errorf("tracked workflow is missing %q", rule)
		}
	}
	plan := mustRenderSkill(t, "clue-plan/skill.md")
	if !strings.Contains(plan, "Explicit plan requests, required delivery links, plan health checks and human decisions still follow this workflow") {
		t.Fatal("optional planning switch must preserve required planning work")
	}
}

func TestUnit_AgenticReviewLoopConvergesOnCurrentCommit(t *testing.T) {
	rendered := map[string]string{}
	for _, name := range skillNames {
		rendered[name+"/skill.md"] = mustRenderSkill(t, name+"/skill.md")
	}

	verify := rendered["clue-verify/skill.md"]
	for _, want := range []string{
		"never ask the human to clear context or initiate a separate review",
		"start a new read-only reviewer without the implementation conversation",
		"recover a tracked change's proposal from branch history",
		"label it `in-context fallback`",
		"In the same pass, review implemented intent alongside correctness, regressions, security and evidence",
		"compare the delivered outcome with the proposal from Git history, accepted requirements and recorded human decisions",
		"The reviewer returns findings without edits",
		"operative requirement or declared intent that is violated",
		"the concrete consequence",
		"Apply authoritative decisions and the repository's explicit lifecycle rules",
		"human-controlled merge does not require duplicate human code review",
		"lifecycle-successor evidence satisfies a requirement when the repository declares that transition",
		"lifecycle-correct state are not actionable defects by themselves",
		"a previous clean result applies only to the commit it reviewed",
		"Do not mark the PR ready with unresolved blocking findings or without such a pass",
		"Report the final review mode, reviewed commit, number of review passes run, how the delivered change aligns with the agreed intent, and advisory findings left open",
		// The severity gate is what makes the loop terminate: an undifferentiated
		// list spends the same effort on a stale figure as on a corpus-breaking
		// defect, and repairing the figure used to restart the whole pass.
		"Every finding is classified **blocking** or **advisory**",
		"a blocking finding is actionable",
		"an advisory is a non-actionable observation for the readiness gate",
		"a reviewer brief cannot redefine the severity model",
		"A finding whose substance is a count, total, population figure, or arithmetic disagreement is **advisory** whatever the brief called it",
		"a wrong, missing, or reused identity remains **blocking**",
		"The reviewer spends no pass re-deriving figures",
		"An advisory repair may ride before a review pass already required by a blocking repair",
		"an advisory first reported by a pass with no blocking findings stays in the handoff for a later change",
		"advisories stay in the verification handoff rather than becoming repair-required conversations",
		"An advisory finding alone does not start another pass",
		"without changing its reviewed commit",
		"Scope that pass to the diff since the reviewed commit plus the carriers those files declare",
		// Reaching the maximum is a report and a question, never permission to
		// publish (PDR-036). The previous rule let a blocking finding on the last
		// pass earn the next one, which read as a bound and never was one. No
		// digit is pinned: the default is C-017's to state and an adopter's to
		// change, so raising it must not move a test.
		"passes** run for one change. That is a maximum, never a quota",
		"a further pass runs only when the immediately preceding pass returned at least one blocking finding",
		"When the maximum is reached and blocking findings remain, stop and report them to the human",
		"ask whether to run further passes; only that answer runs another",
		"a repository that wants a different maximum states it in its own `AGENTS.md` conventions",
		"whether or not the maximum was reached",
		"number of review passes run",
		"the bounded loop is over, and an edit would create a new candidate that this exact-commit rule requires reviewing",
		"Advisories do not become repair-required conversations",
	} {
		if !strings.Contains(verify, want) {
			t.Errorf("clue-verify/skill.md does not contain agentic-review rule %q", want)
		}
	}
	commitCandidate := strings.Index(verify, "commit the complete candidate")
	verifyCandidate := strings.Index(verify, "run the applicable local checks against that commit")
	reviewCandidate := strings.Index(verify, "start a new read-only reviewer")
	if commitCandidate < 0 || verifyCandidate <= commitCandidate || reviewCandidate <= verifyCandidate {
		t.Error("clue-verify must commit the candidate, verify that commit, then start agentic review")
	}

	for _, name := range []string{"clue-delta/skill.md", "clue-extract/skill.md"} {
		if !strings.Contains(rendered[name], "automatic agentic review loop") {
			t.Errorf("%s does not invoke the automatic agentic review loop", name)
		}
	}
}

func TestSanity_GeneratedSkillsCarryMergeHistoryBoundary(t *testing.T) {
	for _, name := range []string{"clue-delta", "clue-extract", "clue-verify"} {
		content := mustRenderSkill(t, name+"/skill.md")
		if !strings.Contains(content, "human accepts the ready pull request with a merge commit") {
			t.Errorf("%s does not state the supported merge-commit acceptance mode", name)
		}
		if !strings.Contains(content, "disable squash and rebase-and-merge") {
			t.Errorf("%s does not reject provenance-losing merge modes", name)
		}
	}
}

func TestAC152_UnitPositive_LifecycleSkillsCarryLivingOverviewLoop(t *testing.T) {
	rendered := map[string]string{}
	for _, name := range []string{"clue-delta", "clue-extract", "clue-upgrade", "clue-verify"} {
		rendered[name] = mustRenderSkill(t, name+"/skill.md")
	}
	for name, want := range map[string]string{
		"clue-delta":   "assess documentation impact",
		"clue-extract": "grouped source-to-target mapping",
		"clue-upgrade": "unactivated architecture or design overview",
		"clue-verify":  "documentation-impact disposition",
	} {
		if !strings.Contains(rendered[name], want) {
			t.Errorf("%s does not carry the living-overview rule %q", name, want)
		}
	}
}

func TestAC152_UnitNegative_LifecycleSkillsDoNotRequireDocumentationHistory(t *testing.T) {
	for _, name := range []string{"clue-delta", "clue-extract", "clue-upgrade", "clue-verify"} {
		content := mustRenderSkill(t, name+"/skill.md")
		if strings.Contains(content, "append a permanent documentation change log") {
			t.Errorf("%s requires a permanent documentation history", name)
		}
	}
}

// boundaryCarriers are the skills whose routing includes the shared review
// boundary, so each one must carry the enforcement rules below unchanged.
var boundaryCarriers = []string{"clue-delta", "clue-extract", "clue-upgrade", "clue-verify"}

func TestAC194_UnitPositive_BoundaryGuidanceChecksTheHostBeforeClaimingACandidate(t *testing.T) {
	for _, name := range boundaryCarriers {
		content := mustRenderFile(t, name+"/references/review-boundary.md")
		for _, want := range []string{
			"before marking a pull request ready for the first time in a repository",
			"find out whether the branch being relied on enforces anything",
			"report what was actually observed",
			"mark the pull request ready without interrupting the human",
			"asked once in a repository, not turned into a ritual at every candidate",
		} {
			if !strings.Contains(content, want) {
				t.Errorf("%s review boundary is missing %q", name, want)
			}
		}
	}
}

func TestAC194_UnitNegative_BoundaryGuidanceNeverInfersEnforcementFromTheRepository(t *testing.T) {
	for _, name := range boundaryCarriers {
		content := mustRenderFile(t, name+"/references/review-boundary.md")
		if !strings.Contains(content, "no check that reads files can see it") {
			t.Errorf("%s does not say a file-reading check cannot observe enforcement", name)
		}
		if strings.Contains(content, "ask the host before every ready mark") {
			t.Errorf("%s turns the one-off check into a per-candidate ritual", name)
		}
		for _, wrong := range []string{
			"`clue validate` reports whether the branch is protected",
			"assume the branch is protected",
		} {
			if strings.Contains(content, wrong) {
				t.Errorf("%s review boundary claims %q", name, wrong)
			}
		}
	}
}

func TestAC195_UnitPositive_MissingEnforcementStopsTheAgentAndOffersTheCommands(t *testing.T) {
	for _, name := range boundaryCarriers {
		content := mustRenderFile(t, name+"/references/review-boundary.md")
		for _, want := range []string{
			"stop and tell the human plainly what is absent",
			"force-push and deletion blocked, the validation check required, pull requests required, an empty bypass list",
			"Propose the exact commands",
		} {
			if !strings.Contains(content, want) {
				t.Errorf("%s review boundary is missing %q", name, want)
			}
		}
	}
}

func TestAC195_UnitNegative_TheAgentNeverReconfiguresTheRepositoryUnasked(t *testing.T) {
	for _, name := range boundaryCarriers {
		content := mustRenderFile(t, name+"/references/review-boundary.md")
		if !strings.Contains(content, "apply them only on explicit authorization in that exchange") {
			t.Errorf("%s does not gate configuration on explicit authorization", name)
		}
		for _, wrong := range []string{
			"configure the branch protection itself",
			"apply the recommended protection automatically",
		} {
			if strings.Contains(content, wrong) {
				t.Errorf("%s review boundary permits %q", name, wrong)
			}
		}
	}
}

func TestAC196_UnitPositive_ADeclinedBoundaryStillReachesReadyWithItsReason(t *testing.T) {
	for _, name := range boundaryCarriers {
		content := mustRenderFile(t, name+"/references/review-boundary.md")
		for _, want := range []string{
			"declines or defers has answered",
			"mark the pull request ready as usual",
			"state in the readiness handoff that the boundary is unenforced, with the reason given",
		} {
			if !strings.Contains(content, want) {
				t.Errorf("%s review boundary is missing %q", name, want)
			}
		}
	}
}

func TestAC196_UnitNegative_AnUnenforcedBoundaryDoesNotWithholdTheCandidate(t *testing.T) {
	for _, name := range boundaryCarriers {
		content := mustRenderFile(t, name+"/references/review-boundary.md")
		for _, wrong := range []string{
			"never mark the pull request ready while the boundary is unenforced",
			"refuse to claim the candidate until protection is configured",
		} {
			if strings.Contains(content, wrong) {
				t.Errorf("%s review boundary withholds the candidate: %q", name, wrong)
			}
		}
		if !strings.Contains(content, "not because it is a failure") {
			t.Errorf("%s does not frame a decline as evidence rather than failure", name)
		}
	}
}

func TestAC193_UnitPositive_AnUnaskableHostIsReportedAsUnknown(t *testing.T) {
	for _, name := range boundaryCarriers {
		content := mustRenderFile(t, name+"/references/review-boundary.md")
		for _, want := range []string{
			"Where there is no way to ask, say that the state is unknown",
			"silence is not a pass",
		} {
			if !strings.Contains(content, want) {
				t.Errorf("%s review boundary is missing %q", name, want)
			}
		}
	}
}

func TestAC193_UnitNegative_AnUnobservedBoundaryIsNeverReportedAsVerified(t *testing.T) {
	for _, name := range boundaryCarriers {
		content := mustRenderFile(t, name+"/references/review-boundary.md")
		if !strings.Contains(content, "reported as verified without being observed is worse") {
			t.Errorf("%s does not forbid an unobserved verified claim", name)
		}
		for _, wrong := range []string{
			"treat an unreachable host as protected",
			"assume enforcement when the host cannot be queried",
		} {
			if strings.Contains(content, wrong) {
				t.Errorf("%s review boundary permits %q", name, wrong)
			}
		}
	}
}

func mustRenderSkill(t *testing.T, relativePath string) string {
	t.Helper()
	directory := strings.TrimSuffix(relativePath, "/skill.md") + "/"
	var content strings.Builder
	for _, file := range mustRender(t) {
		if strings.HasPrefix(file.relativePath, directory) {
			content.Write(file.content)
			content.WriteByte('\n')
		}
	}
	if content.Len() == 0 {
		t.Fatalf("%s was not rendered", relativePath)
	}
	return content.String()

}

func mustRenderFile(t *testing.T, relativePath string) string {
	t.Helper()
	for _, file := range mustRender(t) {
		if file.relativePath == relativePath {
			return string(file.content)
		}
	}
	t.Fatalf("%s was not rendered", relativePath)
	return ""
}

func mustRender(t *testing.T) []renderedFile {
	t.Helper()
	files, err := render()
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// skillFrontmatter parses a rendered entry point's frontmatter block.
func skillFrontmatter(t *testing.T, entrypoint string) map[string]any {
	t.Helper()
	if !strings.HasPrefix(entrypoint, "---\n") {
		t.Fatalf("entry point has no frontmatter:\n%s", entrypoint)
	}
	end := strings.Index(entrypoint[4:], "\n---\n")
	if end < 0 {
		t.Fatalf("entry point frontmatter is unterminated:\n%s", entrypoint)
	}
	var fields map[string]any
	if err := yaml.Unmarshal([]byte(entrypoint[4:4+end]), &fields); err != nil {
		t.Fatalf("entry point frontmatter does not parse: %v", err)
	}
	return fields
}

// AC-217 positive: every generated entry point carries its directory as name
// and a description that opens with its routing summary and says when to use
// it, within the format's length limit.
func TestAC217_UnitPositive_EveryEntryPointNamesItselfAndSaysWhenToUseIt(t *testing.T) {
	for _, name := range skillNames {
		definition := skillDefinitions[name]
		fields := skillFrontmatter(t, mustRenderFile(t, path.Join(name, "skill.md")))
		if fields["name"] != name {
			t.Errorf("%s: name = %v, want its directory", name, fields["name"])
		}
		description, ok := fields["description"].(string)
		if !ok {
			t.Errorf("%s: description is not a string: %#v", name, fields["description"])
			continue
		}
		if !strings.HasPrefix(description, definition.description+" ") || !strings.Contains(description, "Use ") {
			t.Errorf("%s: description does not open with the routing summary and say when to use it: %q", name, description)
		}
		if len(description) > 1024 {
			t.Errorf("%s: description is %d characters, over the 1024 the format allows", name, len(description))
		}
	}
}

// AC-217 negative: no description is empty, shared with another skill, or the
// generated-file comment, and a definition without a when-to-use clause fails.
func TestAC217_UnitNegative_DescriptionsAreDistinctAndNeverTheGeneratedComment(t *testing.T) {
	seen := map[string]string{}
	for _, name := range skillNames {
		description, _ := skillFrontmatter(t, mustRenderFile(t, path.Join(name, "skill.md")))["description"].(string)
		if strings.TrimSpace(description) == "" || strings.Contains(description, "Generated from") || strings.HasPrefix(description, "<!--") {
			t.Errorf("%s: description is empty or the generated-file comment: %q", name, description)
		}
		if other, dup := seen[description]; dup {
			t.Errorf("%s and %s share the description %q", name, other, description)
		}
		seen[description] = name
		if strings.TrimSpace(skillDefinitions[name].whenToUse) == "" {
			t.Errorf("%s: definition has no when-to-use clause", name)
		}
	}
}

func TestAC240_UnitPositive_PublicationIntentIsStatedBeforeBranchingAndFollowsPolicyOrInstruction(t *testing.T) {
	loop := mustRenderFile(t, "clue-delta/references/change-loop.md")
	statesIntent := strings.Index(loop, "State the publication intent first")
	allocates := strings.Index(loop, "clue id next CH")
	if statesIntent < 0 || allocates < 0 || statesIntent > allocates {
		t.Error("change loop must state the publication intent before it allocates an identity or branches")
	}
	boundary := mustRenderFile(t, "clue-delta/references/review-boundary.md")
	for _, want := range []string{
		"### Publication",
		"whether this change will be pushed and whether a hosted pull request will be opened",
		"Under pull-request acceptance the policy is the standing instruction",
		"Under local acceptance neither happens unless the maintainer has asked for it in this conversation",
		"Asking to push is not asking for a pull request, nor the reverse",
	} {
		if !strings.Contains(boundary, want) {
			t.Errorf("review boundary is missing %q", want)
		}
	}
}

func TestAC240_UnitNegative_NoStepPublishesUnconditionallyAndTheChecklistIsScopedToPublishedChanges(t *testing.T) {
	loop := mustRenderFile(t, "clue-delta/references/change-loop.md")
	if strings.Contains(loop, "commit and push it before implementation") {
		t.Error("the propose step still pushes unconditionally")
	}
	if !strings.Contains(loop, "only where the publication intent says so, push it and open the draft PR") {
		t.Error("the propose step does not condition publication on the stated intent")
	}
	checklist := mustRenderFile(t, "clue-verify/references/verification-checklist.md")
	if strings.Contains(checklist, "- [ ] Every working turn on this change that changed anything ended by pushing") {
		t.Error("the push-every-turn item is not scoped to published changes")
	}
	if !strings.Contains(checklist, "Where the change is published, every working turn") {
		t.Error("the verification checklist does not scope its push item to published changes")
	}
}

func TestAC240_UnitNegative_NoLifecycleStepPushesWithoutTheChangeBeingPublished(t *testing.T) {
	loop := mustRenderFile(t, "clue-delta/references/change-loop.md")
	if strings.Contains(loop, "commit and push the ledger with the proposal") {
		t.Error("the branch step still pushes the ledger unconditionally")
	}
	for _, want := range []string{
		"where the change is published, push it with the proposal",
		"leave pushing it, or `clue id coordinate`, to the maintainer",
	} {
		if !strings.Contains(loop, want) {
			t.Errorf("change loop is missing %q", want)
		}
	}
	verify := mustRenderFile(t, "clue-verify/references/agentic-review-loop.md")
	if strings.Contains(verify, "commits and pushes the repairs") {
		t.Error("the review loop still pushes repairs unconditionally")
	}
	if !strings.Contains(verify, "commits the repairs with the turn that made them and, where the change is published, pushes them") {
		t.Error("the review loop does not condition its repair push on publication")
	}
}

func TestAC240_UnitPositive_PullRequestPathStillPublishesAsBefore(t *testing.T) {
	boundary := mustRenderFile(t, "clue-delta/references/review-boundary.md")
	for _, want := range []string{
		"Every working turn that changed anything ends by committing and pushing the change branch",
		"The PR exists from first publication and starts as a draft",
	} {
		if !strings.Contains(boundary, want) {
			t.Errorf("the pull-request path lost %q", want)
		}
	}
}

func TestAC241_UnitPositive_EveryLifecycleSkillAsksForEverydayWordsInReportsAndHandoffs(t *testing.T) {
	for _, skill := range []string{"clue-analysis", "clue-delta", "clue-extract", "clue-plan", "clue-upgrade", "clue-verify"} {
		text := mustRenderFile(t, skill+"/references/readable-references.md")
		for _, want := range []string{
			"in everyday words: say what happened, what is needed from the reader and what comes next",
			"only when the reader asks for it or needs it to act, and then say in a few words what it is",
			"without saying what it means",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not carry %q", skill, want)
			}
		}
	}
}

func TestAC241_UnitNegative_IdentifiersStayWhereTheyAreDataAndNextToNamesInDocuments(t *testing.T) {
	text := mustRenderFile(t, "clue-delta/references/readable-references.md")
	for _, want := range []string{
		"Keep IDs unchanged when they are the data",
		"in a document an identifier beside a name stays allowed",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the readable-reference instruction lost %q", want)
		}
	}
}

// AC-246 positive: every skill that hands a tracked change to a human names
// the proposal's human evidence section as the carrier of Human-class proof.
func TestAC246_UnitPositive_SkillsRecordHumanProofInTheProposal(t *testing.T) {
	for _, skill := range []string{"clue-delta/skill.md", "clue-verify/skill.md", "clue-extract/skill.md"} {
		text := mustRenderSkill(t, skill)
		if !strings.Contains(text, "## Human evidence") {
			t.Errorf("%s does not name the proposal's human evidence section", skill)
		}
	}
	delta := mustRenderSkill(t, "clue-delta/skill.md")
	for _, want := range []string{
		"naming the observer, conditions, observation, result and what was not observed, taken only from what the human actually reported",
		"There is no acceptance brief",
	} {
		if !strings.Contains(delta, want) {
			t.Errorf("clue-delta does not say %q", want)
		}
	}
}

// AC-246 negative: no generated skill still asks for a brief to be written,
// shown, hashed or passed to clue accept.
func TestAC246_UnitNegative_NoSkillAsksForAnAcceptanceBrief(t *testing.T) {
	for _, file := range mustRender(t) {
		text := string(file.content)
		for _, stale := range []string{"--brief", "brief-sha256", "acceptance/brief.md", "fill the acceptance brief", "named in the acceptance brief", "in the ready acceptance brief", "naming it in the acceptance brief", "acceptance brief's"} {
			if strings.Contains(text, stale) {
				t.Errorf("%s still carries %q", file.relativePath, stale)
			}
		}
	}
}

// AC-245 positive: without a brief, verification still records an advisory
// scenario-resolution verdict for each changed criterion, in its handoff.
func TestAC245_UnitPositive_ScenarioVerdictMovesToTheVerificationHandoff(t *testing.T) {
	verify := mustRenderSkill(t, "clue-verify/skill.md")
	for _, want := range []string{"Record an advisory verdict in the verification handoff", "`verifies`, `verifies-something-adjacent`, or `undetermined`", "does not gate `clue validate`"} {
		if !strings.Contains(verify, want) {
			t.Errorf("clue-verify does not say %q", want)
		}
	}
}

// AC-245 negative: the verdict stays advisory and never becomes a finding
// that blocks readiness or a validator failure.
func TestAC245_UnitNegative_ScenarioVerdictIsNotAGate(t *testing.T) {
	verify := mustRenderSkill(t, "clue-verify/skill.md")
	if !strings.Contains(verify, "This scenario-resolution result is not an actionable finding") {
		t.Error("clue-verify no longer says the scenario-resolution verdict is not an actionable finding")
	}
	for _, stale := range []string{"verdict for the acceptance brief", "scenario-resolution verdict is blocking"} {
		if strings.Contains(verify, stale) {
			t.Errorf("clue-verify still says %q", stale)
		}
	}
}
