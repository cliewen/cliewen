// Package migrate upgrades mechanical Cliewen corpus and managed-carrier
// changes without treating init as an updater. It plans every write first,
// refuses ambiguous or locally modified inputs, and applies the complete plan
// only after all preconditions hold.
package migrate

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/cliewen/cliewen/internal/acceptpolicy"
	"github.com/cliewen/cliewen/internal/corpus"
	"github.com/cliewen/cliewen/internal/evidence"
	"github.com/cliewen/cliewen/internal/ledger"
	"github.com/cliewen/cliewen/internal/role"
	"github.com/cliewen/cliewen/internal/scaffold"
	"gopkg.in/yaml.v3"
)

const (
	// MigrationReversalCost adds the required ADR-035 field when the adopter
	// explicitly supplies the semantic routing choice.
	MigrationReversalCost = "MIG-001"
	// MigrationStatusLifecycle maps the old architecture/analysis status to
	// the current default lifecycle.
	MigrationStatusLifecycle = "MIG-002"
	// MigrationManagedCarriers refreshes generated skills and the thin caller.
	MigrationManagedCarriers = "MIG-003"
	// MigrationQualifiedReferences reports bare forge references. It never
	// repairs one: nothing in the file says which repository was meant, and
	// defaulting to the adopter's own slug would convert a confidently wrong
	// reference into a confidently wrong qualified one that no later check
	// can question.
	MigrationQualifiedReferences = "MIG-004"
	// MigrationClaudeEntryPoint reports a Claude Code entry point that never
	// reaches AGENTS.md. It never repairs one: the missing case is already
	// solved by re-running the non-destructive init, and an entry point the
	// adopter wrote themselves is their prose (PDR-022).
	MigrationClaudeEntryPoint = "MIG-005"
	// MigrationHubReleaseCheck reports a routing hub that never asks whether
	// the repository is behind, so no session learns a newer release exists.
	// It never repairs one: the hub is the adopter's own prose, and it is the
	// one file Cliewen may not rewrite without taking their words with it
	// (PDR-023).
	MigrationHubReleaseCheck = "MIG-006"
	// MigrationPromotedConstraints reports a scaffolded constraint still
	// claiming to await a machine check this release implements. It never
	// repairs one: the class is one line, but the promotion trigger beside it
	// is prose, and half-repairing would leave the register contradicting
	// itself in the adopter's own words (ADR-045).
	MigrationPromotedConstraints = "MIG-007"
	// MigrationLedgerBackfill seeds .clue/id-ledger.yaml from the current
	// corpus scan the first time a repository sees it: one live entry per
	// currently-live ID, counters seeded at each prefix's current max, so
	// existing history is not renumbered (ADR-048).
	MigrationLedgerBackfill = "MIG-008"
	// MigrationCompetingWall reports a repository-owned workflow that runs the
	// installed clue binary's validate beside the thin caller. It never
	// repairs one: the
	// job is the adopter's own prose with their pinned versions and intent,
	// and ADR-013 puts their CI outside the shipped surface. Naming the
	// conflict costs them one decision; rewriting it would cost Cliewen the
	// line it holds against every other locally modified carrier (ADR-060).
	MigrationCompetingWall = "MIG-009"
	// MigrationLegacyDecisionLog inventories a legacy decision log and blocks
	// every write until a reviewed tracked change classifies its durable rows and
	// removes the register. Classification is semantic, so migration never
	// guesses a destination or edits the log (PDR-046).
	MigrationLegacyDecisionLog = "MIG-010"
	// MigrationSystemOverviews adds a missing canonical overview bootstrap.
	// The semantic drafting and any source-document relocation remain the
	// lifecycle agent's work, because migration cannot infer either safely.
	MigrationSystemOverviews = "MIG-011"
	// MigrationRoleMarker reports a repository that has not yet declared
	// whether it is Cliewen's source or an adopter. It is a notice and never
	// a finding: every repository onboarded before the marker existed lacks
	// one, and blocking a migration on a file the adopter had no way to
	// write would strand them on the release that introduced it (ADR-062).
	MigrationRoleMarker = "MIG-012"
	// MigrationSpentAnalysis reports an analysis whose plans are complete
	// and whose declared carriers resolve. It writes nothing: retirement is
	// deletion in a reviewed change (ADR-034), and which spike is genuinely
	// finished is a judgment migration never makes (PDR-052).
	MigrationSpentAnalysis = "MIG-013"
	// MigrationProductIntent adds the optional use-case folder's index README
	// and reports a repository that states no vision. The split is the point:
	// the folder is structure with nothing asserted in it, while a vision
	// asserts why a product exists — which a repository cannot prove and a
	// migration must therefore never write (ADR-067).
	MigrationProductIntent = "MIG-014"
	// MigrationLedgerEvents converts the rewrite-oriented ledger to the
	// append-only event representation and installs its union merge rule.
	MigrationLedgerEvents = "MIG-015"
	// MigrationMilestoneLedgerBackfill seeds milestone identities into a
	// ledger that already existed before milestones were covered (P-022/
	// M-092): MigrationLedgerBackfill only runs the first time a repository
	// gets a ledger at all, so a repository that adopted the ledger before
	// milestones were tracked never had a read path for them and its M
	// counter was never seeded. This closes that gap for an already-existing
	// ledger without renumbering or touching any other identity.
	MigrationMilestoneLedgerBackfill = "MIG-016"
	MigrationEvidenceExport          = "MIG-017"
	// MigrationHubRouteNames reports a routing hub that still tells agents to
	// recommend the simple or full route, which PDR-064 renamed direct and
	// tracked. It never repairs one: the hub is the adopter's own prose
	// (PDR-023), and the skills it routes to already use the new names.
	MigrationHubRouteNames = "MIG-018"
	// MigrationIndexHeaders gives each taxonomy folder README that has no
	// frontmatter its type: index header (PDR-065). The README's index block
	// is already generated, so the header is added the same way.
	MigrationIndexHeaders = "MIG-019"
	// MigrationDeliveredHeaders reports a delivered file the adopter owns, such
	// as the hub or the wall checklist, that carries no document header. It
	// never repairs one: those files are the adopter's prose (PDR-023).
	MigrationDeliveredHeaders = "MIG-020"
	// MigrationCriterionLedgerBackfill seeds criterion identities into a
	// ledger that does not carry them: those declared in a criteria file
	// still at draft, which the ledger left out until CH-212, and any other
	// declared criterion it never covered. Allocation increments the stored
	// counter and never reads the corpus (ADR-048), so a declared number the
	// ledger does not know is handed out again; this closes that gap and
	// raises each prefix's counter above every declared number.
	MigrationCriterionLedgerBackfill = "MIG-021"
)

// Options controls planning. Preview is the default; applying a plan is a
// separate command choice so a caller cannot accidentally turn a report into
// writes.
type Options struct {
	ReversalCost string
}

// MigrationDefinition is one ordered, append-only mechanical migration in
// the supported registry.
type MigrationDefinition struct {
	ID          string
	Description string
}

var orderedMigrations = []MigrationDefinition{
	{ID: MigrationReversalCost, Description: "add explicit inferred-meaning reversal routing"},
	{ID: MigrationStatusLifecycle, Description: "map historical architecture and analysis status to the default lifecycle"},
	{ID: MigrationManagedCarriers, Description: "refresh generated skills, mirrors, and the thin CI caller"},
	{ID: MigrationQualifiedReferences, Description: "report external references that name no repository"},
	{ID: MigrationClaudeEntryPoint, Description: "report a Claude Code entry point that never reaches the routing hub"},
	{ID: MigrationHubReleaseCheck, Description: "report a routing hub that never asks whether the repository is behind"},
	{ID: MigrationPromotedConstraints, Description: "report a scaffolded constraint awaiting a machine check this release implements"},
	{ID: MigrationLedgerBackfill, Description: "seed the identity ledger from the current corpus scan"},
	{ID: MigrationCompetingWall, Description: "report a repository-owned workflow that validates beside the thin caller"},
	{ID: MigrationLegacyDecisionLog, Description: "inventory a legacy decision log for reviewed subject classification"},
	{ID: MigrationSystemOverviews, Description: "add missing canonical architecture and design overview bootstraps"},
	{ID: MigrationRoleMarker, Description: "report a repository that has not declared its Cliewen role"},
	{ID: MigrationSpentAnalysis, Description: "report an analysis whose findings a durable artifact now carries"},
	{ID: MigrationProductIntent, Description: "add the optional use-case folder and report a corpus that states no vision"},
	{ID: MigrationLedgerEvents, Description: "make the identity ledger append-only and merge-safe"},
	{ID: MigrationMilestoneLedgerBackfill, Description: "seed milestone identities missing from an already-existing ledger"},
	{ID: MigrationEvidenceExport, Description: "establish repository-owned framework-neutral evidence export"},
	{ID: MigrationHubRouteNames, Description: "report a routing hub that still names the retired simple and full routes"},
	{ID: MigrationIndexHeaders, Description: "give each README under docs/ or changes/ without frontmatter its type: index header"},
	{ID: MigrationDeliveredHeaders, Description: "report a delivered file the adopter owns that carries no document header"},
	{ID: MigrationCriterionLedgerBackfill, Description: "seed criterion identities missing from an already-existing ledger"},
}

// Registry returns the migration order without exposing mutable package state.
func Registry() []MigrationDefinition {
	return append([]MigrationDefinition(nil), orderedMigrations...)
}

// Change is one file replacement in a complete migration plan.
type Change struct {
	Path        string
	Migration   string
	Description string
	Existed     bool
	Before      []byte
	After       []byte
}

// Finding is a blocking condition. A plan with any finding is never applied.
type Finding struct {
	Path      string
	Migration string
	Message   string
}

// Notice is an explicitly non-blocking boundary, such as a missing Claude
// mirror that init never materialized or a symlinked mirror outside the repo.
type Notice struct {
	Path      string
	Migration string
	Message   string
}

// MigrationPlan is the complete preflight result. Changes contain exact before/after
// bytes; callers must not write a subset of them.
type MigrationPlan struct {
	Changes  []Change
	Findings []Finding
	Notices  []Notice
	Target   string
}

var (
	fieldLineRe     = regexp.MustCompile(`(?m)^([ \t]*)([A-Za-z][A-Za-z0-9_-]*):([ \t]*)([^\r\n]*)(\r?\n|$)`)
	callerUsesRe    = regexp.MustCompile(`(?m)^([ \t]*)uses:([ \t]*)(cliewen/cliewen/\.github/workflows/clue-validation\.yml)@([^\s#]+)([ \t]*(?:#.*)?)(\r?\n|$)`)
	callerVersionRe = regexp.MustCompile(`(?m)^([ \t]*)clue-version:([ \t]*)([^\s#]+)([ \t]*(?:#.*)?)(\r?\n|$)`)
	// clue must begin a statement rather than sit anywhere in the line, so a
	// vendored ".github/tools/clue-0.6.0-linux-amd64 validate" path and an
	// echoed sentence mentioning clue validate are both left alone.
	installedValidateRe = regexp.MustCompile(`(^|[;&|(])\s*clue\s+validate(\s|$)`)
)

// releaseManifest is one published release's generated-carrier digests.
type releaseManifest struct {
	Version string
	Files   map[string]string
}

// legacyDigests is the committed release manifest for generated carriers.
// A carrier is replaceable only when its bytes match the release that wrote
// it. This is what distinguishes an old generated file from a locally edited
// one without a hidden state file or a destructive overwrite.
//
// It is an ordered, append-only list rather than a map: releases are reported
// oldest-first, and ordering them by comparison would need semver parsing that
// a lexicographic sort gets wrong the moment a minor reaches two digits
// (0.10.0 before 0.9.0). Append each new release at the end.
var legacyDigests = []releaseManifest{
	{Version: "0.5.1", Files: map[string]string{
		"clue-analysis/skill.md":            "9dc9cbf5482dfce9ba78bcc47eae205ab7f65a29061c5614580fbcfb704d430f",
		"clue-delta/skill.md":               "a6ede82283531f71edb53773a7cad477ceae1a7cd97957d74be0f12dec4a9ddc",
		"clue-extract/mappings/openspec.md": "a6d40a7d9b213d58c935b1d343dcb27e3efacde7b1e8a80745c60e724bbc68e4",
		"clue-extract/skill.md":             "98730f6edc2f2170ce1179d3f907ab127db9baab4b1ddedc68718deac1411bd1",
		"clue-plan/skill.md":                "b23af904b43543cfe2616fc7273b9f630105230983a844de415c393024acb048",
		"clue-verify/skill.md":              "788a1d6219248f8f8cd169d2858f20617aae036a7f56c06099f199c8e0776b76",
	}},
	{Version: "0.6.0", Files: map[string]string{
		"clue-analysis/skill.md":            "fb97a73b58a466b45d8d47f9cb3a7b3e54d73c9c93877e23637e827fe7bdb6e7",
		"clue-delta/skill.md":               "322c9d3bbce9580ba2b0091a2bbf4743eea3c283f5c679af7c4eb7a122ed364f",
		"clue-extract/mappings/openspec.md": "3673fe7bb66237d8d73c42158581c9ed33c5c53cb3aa89bdbde6312151dd37ea",
		"clue-extract/skill.md":             "d197867a2a33a5adf8d827c9823313a111ff5d19660e9eb7f6d237cdf9cfc1f3",
		"clue-plan/skill.md":                "deb6221dd6b612eac16c8d36acdc8f93807bc02c2bf1c3827f5a1e45e6dba2d7",
		"clue-verify/skill.md":              "e2e078899834b9e5719e300aedb80dec470d2675c6188927f77c69af57e94a34",
	}},
	{Version: "0.7.0", Files: map[string]string{
		"clue-analysis/skill.md":            "6194cb804f08133ef3b3e87c39a7616bf9cb2115fe759598e796ba66df967dd4",
		"clue-delta/skill.md":               "e336c2df69fc1be9d5aeebe81b3989dae65187703172ff283120c5aff76e73bc",
		"clue-extract/mappings/madr.md":     "96dfb83213387ab16b4927870b21533646eeb8fadae164555cdeccd51fe503e5",
		"clue-extract/mappings/openspec.md": "97d0aaa79644bea5bd6bf6000354d7e66d0ca005eb7fe936b672d961001cfc38",
		"clue-extract/skill.md":             "960a77ba250367bca319e708272b78fdeed01683adef5c83c55d6d0f8b4d584e",
		"clue-plan/skill.md":                "0a2b4e3a7c8dbe63247087e08942b3211c42e7d6693de4751fa842a5ebc87497",
		"clue-verify/skill.md":              "faa1b050e5a440d00ee7cff110aca4e1516507f7c8b035ac2e4b36d51f068bed",
	}},
	{Version: "0.8.0", Files: map[string]string{
		"clue-analysis/skill.md":            "8a4967df0c74e6fe2b3ef6f857a925d8798ed16152d3ebf503bc64abaab34c5b",
		"clue-delta/skill.md":               "2fd3516de8b8ab9bc7f1fe24e7fca42df5c33b6fbed8c3ce08fb1317e87c347c",
		"clue-extract/mappings/madr.md":     "96dfb83213387ab16b4927870b21533646eeb8fadae164555cdeccd51fe503e5",
		"clue-extract/mappings/openspec.md": "97d0aaa79644bea5bd6bf6000354d7e66d0ca005eb7fe936b672d961001cfc38",
		"clue-extract/skill.md":             "070b5bf6ff4fd6159166d645d01693de0404e42124cbbcc5dcfd14139ba3af64",
		"clue-plan/skill.md":                "af8dee537456644e99607a702da136467f7fd8967bea950fe8b5a3e5bf6f8661",
		"clue-verify/skill.md":              "44fc206073addf90763def2ca682a86ddbf10395e0dfa72332bda56da094bfec",
	}},
	{Version: "0.9.0", Files: map[string]string{
		"clue-analysis/skill.md":            "c472b39311b43cd2c2c8bba1c7de9e1361bf2465de3dc3f6cf3879c5fcf0377f",
		"clue-delta/skill.md":               "a229f48814099930a7df5781b1302bbc97bb602f2179e56f5942218a8b518145",
		"clue-extract/mappings/madr.md":     "96dfb83213387ab16b4927870b21533646eeb8fadae164555cdeccd51fe503e5",
		"clue-extract/mappings/openspec.md": "d58fc65df6f240197e291cd48b250f11676e6d9992147934cd87800ccd58905d",
		"clue-extract/skill.md":             "ef0bc657288a1d5adec5d8980a8c705aff4c9f964d9eb27fd62987bd9cabadb0",
		"clue-plan/skill.md":                "bf6a4e4cd1fa5b6ed8b318687f5da51c0837415e66ae9e48c1c34ff4b2c7e324",
		"clue-verify/skill.md":              "23a409a732255da58412785f7b06fe52923966fe16bcd23250369faf09c920b6",
	}},
	{Version: "0.10.0", Files: map[string]string{
		"clue-analysis/skill.md":            "ba8034351ddd23cd798d3bd024f8bb96dc04ee144cd58c9f0ad0b16ec832292d",
		"clue-delta/skill.md":               "3a73f16e42caf9f232abe435374acc87bf28fb9f0039849e2dd61f1fb30503de",
		"clue-extract/mappings/madr.md":     "96dfb83213387ab16b4927870b21533646eeb8fadae164555cdeccd51fe503e5",
		"clue-extract/mappings/openspec.md": "d58fc65df6f240197e291cd48b250f11676e6d9992147934cd87800ccd58905d",
		"clue-extract/skill.md":             "814ca9d06a9d10630593603f938ff6c0ee631ccafb1366ddd9b024e731c0be45",
		"clue-plan/skill.md":                "2b498fba3343f1fe336291b56776fa3467b397a15e6704608a9c5946d52dc7f3",
		"clue-verify/skill.md":              "26328abab11cc271b1dc88bf05660d4ad523ae1dddc2d746874794902f9575b6",
	}},
	{Version: "0.11.0", Files: map[string]string{
		"clue-analysis/skill.md":            "53f2eb7297fb250a70299a851998cd3177965a7d5596f135ea648130e01de3c1",
		"clue-delta/skill.md":               "95b34bfd7c4b80e145fa63a5522688264b02be4849dd9fb5550a825f510f6b2e",
		"clue-extract/mappings/madr.md":     "96dfb83213387ab16b4927870b21533646eeb8fadae164555cdeccd51fe503e5",
		"clue-extract/mappings/openspec.md": "1144b08bad8e752d8286efd6f6a0085f179729c728bc7ec56e19b0f5694578e9",
		"clue-extract/skill.md":             "b9b4698b7b143c8f386ce61712c712df71a5e299a906be1831a7cba6504d6e27",
		"clue-plan/skill.md":                "2130fc3367272b608644a454b3d1347f6efe8e437b072fa5a46e4ec9c52a5e40",
		"clue-verify/skill.md":              "2e03bd7a0ba62137d08a4c5251dc6bc113c2e52e1202b5f6405f26063a32f758",
	}},
	// 0.11.1 is deliberately absent. Its stamp merged, but the tagging gate
	// rejected the release for missing migration guidance, so no tag and no
	// artifacts were ever published. No repository can be carrying 0.11.1
	// carriers, and listing digests for a release that does not exist would
	// invite a later reader to trust a version they cannot install.
	{Version: "0.11.2", Files: map[string]string{
		"clue-analysis/skill.md":            "d1683922661b8ca9618110184f7bd7722f1af34a2e1e034fd74214c20033f9e1",
		"clue-delta/skill.md":               "fecad3c155534b07ca22d16cfcf1a6c25fa9b0aacf9d29545d80f705254f76b7",
		"clue-extract/mappings/madr.md":     "96dfb83213387ab16b4927870b21533646eeb8fadae164555cdeccd51fe503e5",
		"clue-extract/mappings/openspec.md": "1144b08bad8e752d8286efd6f6a0085f179729c728bc7ec56e19b0f5694578e9",
		"clue-extract/skill.md":             "d65bef335a7bd4bc40e86931c2ed757ddf908166c80616613f51f1a01d32c7b0",
		"clue-plan/skill.md":                "c10aa23feeb26f96bcc3d8698a6780e10ecd29e4e83d775b44b341133168ce46",
		"clue-verify/skill.md":              "0d5e3b4e627ec5891b552b5602af5731b0d3a582bf19fc828ea32c0f543c9543",
	}},
	{Version: "0.12.0", Files: map[string]string{
		"clue-analysis/skill.md":            "9b0b5d3d1caec7a4be0965402f4927768986a3b6c401bc5133b1bdbeab54d511",
		"clue-delta/skill.md":               "0424704b66563f9cca8354a7f3076e9087ac009e7bf8b5e288bfec0422e76941",
		"clue-extract/mappings/madr.md":     "96dfb83213387ab16b4927870b21533646eeb8fadae164555cdeccd51fe503e5",
		"clue-extract/mappings/openspec.md": "1144b08bad8e752d8286efd6f6a0085f179729c728bc7ec56e19b0f5694578e9",
		"clue-extract/skill.md":             "f99e5178ec4a7d2aeba932a17e6860825fecb9a079ee0d2d9ea31e45e21675d4",
		"clue-plan/skill.md":                "d26e293d2b79ef5fa4f7b7835152a4375f1830ac3903d36ad159cec8f8006f51",
		"clue-verify/skill.md":              "4966bae6e2a08267171fd738e44703fd4adc5a156d4b63b22abc604a85a3dd88",
	}},
	{Version: "0.13.0", Files: map[string]string{
		"clue-analysis/skill.md":            "83db4f82f018a4d5f54f9ef31619bae2740f4c5871f2541b3117e690e082593f",
		"clue-delta/skill.md":               "5f589e1e5f78eefabeb31a876c9b725be8cbc5e4eb3d2605fd3125bc8a368de5",
		"clue-extract/mappings/madr.md":     "98052e751deebf7b54c896b38bf3045e9ef0f1fd3031797276a5bd224a233368",
		"clue-extract/mappings/openspec.md": "fae55e84bab2966abf5fc2bd23ae3c96784dbe0443e026e79908f46608250992",
		"clue-extract/skill.md":             "62aa838fec95cb54a15849b7b63ddf4822ea73c7820a8deaae060b5692e17a50",
		"clue-plan/skill.md":                "06ce958309f32f6d878555b7e18698de719ab8af5be361ec9164a98fa45829fd",
		"clue-upgrade/skill.md":             "d598f7156146e9824376234406c0e033bec502019cbd6ef426c09f3d65540e66",
		"clue-verify/skill.md":              "c93bb5cff4333fcedb7d4667bda1cd1cac1dd6e5cc8939bfcf7b5bec8241d58b",
	}},
	{Version: "0.14.0", Files: map[string]string{
		"clue-analysis/skill.md":            "d567ca318b414321b999c17ddf552d11792657471c8e0e09711b43ebbddabcf3",
		"clue-delta/skill.md":               "9f3edd46c5c9114ad27aed554395242caf2c518c214f47513305c4921727b3b1",
		"clue-extract/mappings/madr.md":     "98052e751deebf7b54c896b38bf3045e9ef0f1fd3031797276a5bd224a233368",
		"clue-extract/mappings/openspec.md": "30e1602709f83e6f10fe4878e289b983b6b241669008cb47ed5670871fb146b3",
		"clue-extract/skill.md":             "d15ddffe671abbd9913019502f6ce17d8a7573f777d3b69ca6e0ca0ffb30eb8b",
		"clue-plan/skill.md":                "5e0d9778498300c353ec86c2c5d15645b87b0dc959665b541452e25713746da1",
		"clue-upgrade/skill.md":             "220e6e88663c323b92873e1a3001a0ee9d74a94200707a62d3f78e63d74fe007",
		"clue-verify/skill.md":              "de0a7e47d48c458addeddbaf074b7fc8028c3bdff3c015e1ea814ea5537331dc",
	}},
	{Version: "0.14.1", Files: map[string]string{
		"clue-analysis/skill.md":            "7f338f95f2e6d6dabb1b11f594fd523143cc8740cb435e0d7bfae2967491cc08",
		"clue-delta/skill.md":               "8fbbf2eef1257e93283c62fd8e0f284adbc5f119c38c3911dc1cc20067ad1b77",
		"clue-extract/mappings/madr.md":     "98052e751deebf7b54c896b38bf3045e9ef0f1fd3031797276a5bd224a233368",
		"clue-extract/mappings/openspec.md": "30e1602709f83e6f10fe4878e289b983b6b241669008cb47ed5670871fb146b3",
		"clue-extract/skill.md":             "f8686cb98310930c27b7815ed09e11b58665ade5190036ba9172f74d4a3e2c8a",
		"clue-plan/skill.md":                "c09c098b1863232d027187e385e2cf4ab7049386f7a9007a530f7adf026cb835",
		"clue-upgrade/skill.md":             "37896d7f1ebbe5daf1bc19e1edebd812c9f34af28ea9710abb93982d8a4260f8",
		"clue-verify/skill.md":              "57885f8f31006f17fe508a65e8b5dff222aeb28d85b3082269c156517b69040e",
	}},
	{Version: "0.15.0", Files: map[string]string{
		"clue-analysis/references/analysis-workflow.md":           "52644e5b047b46a4e42d8ad99c2fb1bef8a94d4e8336a76b3468b150f70533f5",
		"clue-analysis/references/decision-records.md":            "b1cf3686868fdb2d985805327292835a81c6d6db6c40b4ce56d37e70f896c32b",
		"clue-analysis/skill.md":                                  "a7c965c15840ee7de555a9a4bfafcd782c3063c1902b40290b70b9a2fbd34f66",
		"clue-delta/references/change-loop.md":                    "546feb579d23b68278339934635dc60711ecd182b491e1e359e4cdff34c400c1",
		"clue-delta/references/change-scope-and-tiers.md":         "8ca93b8db4973ce7e5a5726875bb6f821edc243e17f77fb54fc139a3d5288ed2",
		"clue-delta/references/decision-records.md":               "b1cf3686868fdb2d985805327292835a81c6d6db6c40b4ce56d37e70f896c32b",
		"clue-delta/references/durable-work-state.md":             "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-delta/references/repository-local-conventions.md":   "fbec7a1e83d83233da7a765370a198b7c0fe121b6c7c5f3ec29cd770c135c441",
		"clue-delta/references/review-boundary.md":                "eeda65533aebfd911985d1645369f37acd5db9818957a57ca3ccf597d8ac8477",
		"clue-delta/skill.md":                                     "206af35dec059db56bd8144b8b0717851f60d500e98a4e113e30c1bf34bb8adc",
		"clue-extract/mappings/madr.md":                           "98052e751deebf7b54c896b38bf3045e9ef0f1fd3031797276a5bd224a233368",
		"clue-extract/mappings/openspec.md":                       "30e1602709f83e6f10fe4878e289b983b6b241669008cb47ed5670871fb146b3",
		"clue-extract/references/boundaries.md":                   "96b13b6c5be47379d05af9fda59fcb17e6cab0cffc150079d55330c2fc34aa8c",
		"clue-extract/references/decision-records.md":             "b1cf3686868fdb2d985805327292835a81c6d6db6c40b4ce56d37e70f896c32b",
		"clue-extract/references/durable-work-state.md":           "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-extract/references/rehearsal-before-mutation.md":    "bf7c99e91a21554257c64ec7ad58022f5a7ad7f7b7eb5b251516df62ef680590",
		"clue-extract/references/repository-local-conventions.md": "fbec7a1e83d83233da7a765370a198b7c0fe121b6c7c5f3ec29cd770c135c441",
		"clue-extract/references/review-boundary.md":              "eeda65533aebfd911985d1645369f37acd5db9818957a57ca3ccf597d8ac8477",
		"clue-extract/references/source-mappings.md":              "8434028c8b46c95e4d524dcf9039bfae686691d4d0910c7284c34427236bd333",
		"clue-extract/references/target-contract.md":              "6277dfb4772b385ac77bd1538014d5612e5b79954913be3b77aa0d2375a908bf",
		"clue-extract/skill.md":                                   "e7640d6124e0512fde92ff973bf50d590397366d9743c84a779a40f71d529399",
		"clue-plan/references/decision-records.md":                "b1cf3686868fdb2d985805327292835a81c6d6db6c40b4ce56d37e70f896c32b",
		"clue-plan/references/planning-workflow.md":               "0450226aa575058af61ac89f33067628e15e1fa9b13ea339711c9165c9c1ef86",
		"clue-plan/skill.md":                                      "afc7b7f30340e759a51b260902293f050d86a513011a47cbe98b4610480fe21d",
		"clue-upgrade/references/change-scope-and-tiers.md":       "8ca93b8db4973ce7e5a5726875bb6f821edc243e17f77fb54fc139a3d5288ed2",
		"clue-upgrade/references/decision-records.md":             "b1cf3686868fdb2d985805327292835a81c6d6db6c40b4ce56d37e70f896c32b",
		"clue-upgrade/references/durable-work-state.md":           "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-upgrade/references/repository-local-conventions.md": "fbec7a1e83d83233da7a765370a198b7c0fe121b6c7c5f3ec29cd770c135c441",
		"clue-upgrade/references/review-boundary.md":              "eeda65533aebfd911985d1645369f37acd5db9818957a57ca3ccf597d8ac8477",
		"clue-upgrade/references/upgrade-workflow.md":             "6a7887509b29d46c101b0407239f8a657e3ac886806121421941637bc3759fbb",
		"clue-upgrade/skill.md":                                   "6e0fd390e2a66fd322036c49e9f3e5d24d6e2148a954bc12b54d0962ff42e09a",
		"clue-verify/references/agentic-review-loop.md":           "d84dbafd2b895ce1c2721ec2a1967824c468e5b9cb708e7293fb0343cd4b9244",
		"clue-verify/references/change-scope-and-tiers.md":        "8ca93b8db4973ce7e5a5726875bb6f821edc243e17f77fb54fc139a3d5288ed2",
		"clue-verify/references/decision-records.md":              "b1cf3686868fdb2d985805327292835a81c6d6db6c40b4ce56d37e70f896c32b",
		"clue-verify/references/durable-work-state.md":            "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-verify/references/repository-local-conventions.md":  "fbec7a1e83d83233da7a765370a198b7c0fe121b6c7c5f3ec29cd770c135c441",
		"clue-verify/references/review-boundary.md":               "eeda65533aebfd911985d1645369f37acd5db9818957a57ca3ccf597d8ac8477",
		"clue-verify/references/verification-checklist.md":        "277650c08da2d5b886447a0c34674079a1334a4e3f6cb097a3afe9b1022406e0",
		"clue-verify/skill.md":                                    "ef234167ed29295ba040e2766d8d070bbf61fdc76def8ee982a6ad41f94ec17e",
	}},
	{Version: "0.16.0", Files: map[string]string{
		"clue-analysis/references/analysis-workflow.md":           "52644e5b047b46a4e42d8ad99c2fb1bef8a94d4e8336a76b3468b150f70533f5",
		"clue-analysis/references/decision-records.md":            "b1cf3686868fdb2d985805327292835a81c6d6db6c40b4ce56d37e70f896c32b",
		"clue-analysis/skill.md":                                  "2d885ccc7617fbcbbb7f1c4b1ab69bfc549062dc2a7e9273d1c1ea013e185bc6",
		"clue-delta/references/change-loop.md":                    "e7ef6f213316db1eb7c3dad2888a6096513eb72c3818e4f3a730951974ea6b89",
		"clue-delta/references/change-scope-and-tiers.md":         "8310c048d6416ba12dd836e0f4e88a15f050e755e75c7d1360d685df58320b3d",
		"clue-delta/references/decision-records.md":               "b1cf3686868fdb2d985805327292835a81c6d6db6c40b4ce56d37e70f896c32b",
		"clue-delta/references/durable-work-state.md":             "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-delta/references/repository-local-conventions.md":   "0a0ed3e65b14fe059b2fc1415debcc2eaffe02e20d0a0b1f9df6e81e428e2aeb",
		"clue-delta/references/review-boundary.md":                "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-delta/skill.md":                                     "ae7168d6fdc0200548d4c47de4ce583fa07add3257b39189186b277af3b7ae91",
		"clue-extract/mappings/madr.md":                           "98052e751deebf7b54c896b38bf3045e9ef0f1fd3031797276a5bd224a233368",
		"clue-extract/mappings/openspec.md":                       "30e1602709f83e6f10fe4878e289b983b6b241669008cb47ed5670871fb146b3",
		"clue-extract/references/boundaries.md":                   "96b13b6c5be47379d05af9fda59fcb17e6cab0cffc150079d55330c2fc34aa8c",
		"clue-extract/references/decision-records.md":             "b1cf3686868fdb2d985805327292835a81c6d6db6c40b4ce56d37e70f896c32b",
		"clue-extract/references/durable-work-state.md":           "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-extract/references/rehearsal-before-mutation.md":    "bf7c99e91a21554257c64ec7ad58022f5a7ad7f7b7eb5b251516df62ef680590",
		"clue-extract/references/repository-local-conventions.md": "0a0ed3e65b14fe059b2fc1415debcc2eaffe02e20d0a0b1f9df6e81e428e2aeb",
		"clue-extract/references/review-boundary.md":              "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-extract/references/source-mappings.md":              "8434028c8b46c95e4d524dcf9039bfae686691d4d0910c7284c34427236bd333",
		"clue-extract/references/target-contract.md":              "6277dfb4772b385ac77bd1538014d5612e5b79954913be3b77aa0d2375a908bf",
		"clue-extract/skill.md":                                   "6e324a12bca6ae3f5c3d61dbc547846ad353100865c782684364600f91c0293c",
		"clue-plan/references/decision-records.md":                "b1cf3686868fdb2d985805327292835a81c6d6db6c40b4ce56d37e70f896c32b",
		"clue-plan/references/planning-workflow.md":               "0450226aa575058af61ac89f33067628e15e1fa9b13ea339711c9165c9c1ef86",
		"clue-plan/skill.md":                                      "e759a10e6ad5f492fcfe63fa40627967e40eae0eaefbeb538e6a46e9bd3fb045",
		"clue-upgrade/references/change-scope-and-tiers.md":       "8310c048d6416ba12dd836e0f4e88a15f050e755e75c7d1360d685df58320b3d",
		"clue-upgrade/references/decision-records.md":             "b1cf3686868fdb2d985805327292835a81c6d6db6c40b4ce56d37e70f896c32b",
		"clue-upgrade/references/durable-work-state.md":           "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-upgrade/references/repository-local-conventions.md": "0a0ed3e65b14fe059b2fc1415debcc2eaffe02e20d0a0b1f9df6e81e428e2aeb",
		"clue-upgrade/references/review-boundary.md":              "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-upgrade/references/upgrade-workflow.md":             "6a7887509b29d46c101b0407239f8a657e3ac886806121421941637bc3759fbb",
		"clue-upgrade/skill.md":                                   "a75dbd577b983951763802d6798da6f669a79dfe8944ba11de82c2c2472c4723",
		"clue-verify/references/agentic-review-loop.md":           "715da92d78480e6668ccaf8050b21f38d123e6fe52b26543a34c6f133241d62c",
		"clue-verify/references/change-scope-and-tiers.md":        "8310c048d6416ba12dd836e0f4e88a15f050e755e75c7d1360d685df58320b3d",
		"clue-verify/references/decision-records.md":              "b1cf3686868fdb2d985805327292835a81c6d6db6c40b4ce56d37e70f896c32b",
		"clue-verify/references/durable-work-state.md":            "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-verify/references/repository-local-conventions.md":  "0a0ed3e65b14fe059b2fc1415debcc2eaffe02e20d0a0b1f9df6e81e428e2aeb",
		"clue-verify/references/review-boundary.md":               "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-verify/references/verification-checklist.md":        "399e382c0544ab1738920472137608f74ecdf2d989e2797240eb5b15e3b98229",
		"clue-verify/skill.md":                                    "695f9d583a6847b0bd70dd19a146061faeaa3c297d827d3f51a095aa72c5cfb3",
	}},
	{Version: "0.17.0", Files: map[string]string{
		"clue-analysis/skill.md":                      "77c3d5a91da1648553a0e25507d4bc683ca7909a9b11ea79822d36f1c2ad5017",
		"clue-delta/skill.md":                         "fb7325d0ebadc643500f57bcf1cb8fc2b5f12282c9f55612ea40c010d52caf0d",
		"clue-extract/skill.md":                       "9f3c16db697790e634df64b1bb0ed8624c1c6b8dff61e85c2127021c22ecc51b",
		"clue-plan/skill.md":                          "3c02cbf2a4172943bc63e5916caf5c5d2bbde1b9622ddfc07b7c8a453925324f",
		"clue-upgrade/references/upgrade-workflow.md": "b7641b6be4fc28a61b6ed09cb2cce31fea5b0581eaf106fd0dba93bf18fdbd05",
		"clue-upgrade/skill.md":                       "e2eed2fd3f8c7514c3149b2e4c9c6e0ad3e2717386fdccb62ddaf922a0dd6292",
		"clue-verify/skill.md":                        "58c8cbe417993cfcb58102687de7b78108707a0fe65220da9733cbc0354fcf78",
	}},
	{Version: "0.18.0", Files: map[string]string{
		"clue-analysis/skill.md":                      "be989fd6b0eb147aca0736f0e1c5c12ffcbb711c8a16dfb62f9c83edf4e040bb",
		"clue-delta/skill.md":                         "5912f0aa7cda014bd458ab20fc29e7b38a6df835611fcb318eeec16e4253ea73",
		"clue-extract/skill.md":                       "69e4d78b73f581659b9f57bc1f67f8d69899340c7a13bcf1c8d883d81358481f",
		"clue-plan/skill.md":                          "84e1e9ebbc363f51e17787360e6987f6b5e6933e98d32aa800c29ad8a705ae4e",
		"clue-upgrade/references/upgrade-workflow.md": "2c853f9479162feadd596df40ad3295b0bc3f4bba15b063453bce0a0a5d2c5e6",
		"clue-upgrade/skill.md":                       "f266b34423297af3adcddce9d92117d431c91dabd15f4061e51367d798a5b28d",
		"clue-verify/skill.md":                        "482fde6a9d3bbbbd61e832fc8dde8bf9dfca9d158c2852c669097eb9c69582a6",
	}},
	{Version: "0.19.0", Files: map[string]string{
		"clue-analysis/references/decision-records.md": "8fb311b41e3ff51c64183afd60de398786d91742cb3b0bb56fdca860cc5e6ea4",
		"clue-analysis/skill.md":                       "b7e1739feb4bd282131a1ca06d716c8ea2ccd9854724ea7ea76bea3d4f9fc964",
		"clue-delta/references/change-loop.md":         "13027a969c5d52cb372cc6867614d6f146bcd5d4d7641083e13bb6c430e7e22e",
		"clue-delta/references/decision-records.md":    "8fb311b41e3ff51c64183afd60de398786d91742cb3b0bb56fdca860cc5e6ea4",
		"clue-delta/skill.md":                          "383a4b2f503eb9ae8cddcd2978a8e578a175b4feed8555f3d0960a9c7e9b38f6",
		"clue-extract/mappings/madr.md":                "ada94471063f7d76c6b4f92f6cad08fe8bade409eb6ad13177e8efae0e9ebd9e",
		"clue-extract/references/decision-records.md":  "8fb311b41e3ff51c64183afd60de398786d91742cb3b0bb56fdca860cc5e6ea4",
		"clue-extract/references/target-contract.md":   "dfb8c24869c4b4d958e87e065c2dbf274b6b11d6cddf0e4e601b5b6d38c1a09e",
		"clue-extract/skill.md":                        "502bc96fc42bcbcdfc3b9de75e897c7c35eaeeb837bc07f31acd424d2de306bc",
		"clue-plan/references/decision-records.md":     "8fb311b41e3ff51c64183afd60de398786d91742cb3b0bb56fdca860cc5e6ea4",
		"clue-plan/skill.md":                           "770772e2133a540ef08010113e6bf3c2ce106e381b11754ccc0f9298970e2950",
		"clue-upgrade/references/decision-records.md":  "8fb311b41e3ff51c64183afd60de398786d91742cb3b0bb56fdca860cc5e6ea4",
		"clue-upgrade/references/upgrade-workflow.md":  "2c853f9479162feadd596df40ad3295b0bc3f4bba15b063453bce0a0a5d2c5e6",
		"clue-upgrade/skill.md":                        "31a6dfbaaf8ef98734ea3e53728dddc93ba7d63fecac2881e9e074328d9b8f04",
		"clue-verify/references/decision-records.md":   "8fb311b41e3ff51c64183afd60de398786d91742cb3b0bb56fdca860cc5e6ea4",
		"clue-verify/skill.md":                         "6f6b1287c5ca830101577c0436a2ed9dec3bcf14b7b3d3951ef60c3cc4e7c753",
	}},
	{Version: "0.20.0", Files: map[string]string{
		"clue-analysis/skill.md":                      "d7f806e81965f599c80d9994a037be58bb192b581345454280a07c45e2ae9f75",
		"clue-delta/skill.md":                         "5c63975bac986f0a6120440a522ad0b65b9d297296ceddaa008739bdec9a4c05",
		"clue-extract/skill.md":                       "bb192a2d236f130e48e02cae5fc4cdb9ce300e83629d051b65252364a34b149d",
		"clue-plan/skill.md":                          "ef380a9234651360884c1b28dbfd03464c2af42508ee63fe61f05e9533d73999",
		"clue-upgrade/references/upgrade-workflow.md": "385ab1efac07b5e61bde52b8a480336d7e27ac3a12b0f9a815295a2aa37c4248",
		"clue-upgrade/skill.md":                       "2bcb70eff85ba013ffdcf9f0e2a7efc52444d52cc47bbc15e8dc44eed1e4657a",
		"clue-verify/skill.md":                        "1d484f0db44e35b21fde3337a1768f1f73283d0cea8c0dc7eed9dc3084a9b60d",
	}},
	{Version: "0.21.0", Files: map[string]string{
		"clue-analysis/references/analysis-workflow.md":           "52644e5b047b46a4e42d8ad99c2fb1bef8a94d4e8336a76b3468b150f70533f5",
		"clue-analysis/references/decision-records.md":            "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-analysis/skill.md":                                  "67149b26b4e49f74b2161c6937f685f05c12bef0b42e3df7dc992d2930749921",
		"clue-delta/references/change-loop.md":                    "58b32c7fb48e27696373aca05e7d18cf475a86a8fcc0f68f4cd22844cb1869fe",
		"clue-delta/references/change-scope-and-tiers.md":         "8310c048d6416ba12dd836e0f4e88a15f050e755e75c7d1360d685df58320b3d",
		"clue-delta/references/decision-records.md":               "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-delta/references/durable-work-state.md":             "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-delta/references/repository-local-conventions.md":   "0a0ed3e65b14fe059b2fc1415debcc2eaffe02e20d0a0b1f9df6e81e428e2aeb",
		"clue-delta/references/review-boundary.md":                "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-delta/skill.md":                                     "e901802a5b7e1b40f6228e77a1ab53ea5881beafc4cf50818916ea71f88b6973",
		"clue-extract/mappings/madr.md":                           "ada94471063f7d76c6b4f92f6cad08fe8bade409eb6ad13177e8efae0e9ebd9e",
		"clue-extract/mappings/openspec.md":                       "f119af12d71572faa5d028e9dac99c7baf5ec05396c885c2fb47cb7dbe9f6992",
		"clue-extract/references/boundaries.md":                   "96b13b6c5be47379d05af9fda59fcb17e6cab0cffc150079d55330c2fc34aa8c",
		"clue-extract/references/decision-records.md":             "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-extract/references/durable-work-state.md":           "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-extract/references/rehearsal-before-mutation.md":    "bf7c99e91a21554257c64ec7ad58022f5a7ad7f7b7eb5b251516df62ef680590",
		"clue-extract/references/repository-local-conventions.md": "0a0ed3e65b14fe059b2fc1415debcc2eaffe02e20d0a0b1f9df6e81e428e2aeb",
		"clue-extract/references/review-boundary.md":              "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-extract/references/source-mappings.md":              "8434028c8b46c95e4d524dcf9039bfae686691d4d0910c7284c34427236bd333",
		"clue-extract/references/target-contract.md":              "412e6e62f5053a65977b4ac2667ae96648ce6801d982a3b7e8f8b452e7cb0b24",
		"clue-extract/skill.md":                                   "a11a1ccee60dc5a060a5da0d68b3486b6c2642898ef6bc0d7a4baca459c62919",
		"clue-plan/references/decision-records.md":                "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-plan/references/planning-workflow.md":               "0450226aa575058af61ac89f33067628e15e1fa9b13ea339711c9165c9c1ef86",
		"clue-plan/skill.md":                                      "b14b37d1211461c8267cc8983d421441dfe7ca305692ce9423b3451b73994665",
		"clue-upgrade/references/change-scope-and-tiers.md":       "8310c048d6416ba12dd836e0f4e88a15f050e755e75c7d1360d685df58320b3d",
		"clue-upgrade/references/decision-records.md":             "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-upgrade/references/durable-work-state.md":           "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-upgrade/references/repository-local-conventions.md": "0a0ed3e65b14fe059b2fc1415debcc2eaffe02e20d0a0b1f9df6e81e428e2aeb",
		"clue-upgrade/references/review-boundary.md":              "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-upgrade/references/upgrade-workflow.md":             "8b626445e5008b068fc46b5906dffba6678b66f96224cbffa7530c1ffa19fe94",
		"clue-upgrade/skill.md":                                   "c1bc45a637f24b714bb17d1741375c703b1841c04c9fb5e38c85aaa467a52840",
		"clue-verify/references/agentic-review-loop.md":           "715da92d78480e6668ccaf8050b21f38d123e6fe52b26543a34c6f133241d62c",
		"clue-verify/references/change-scope-and-tiers.md":        "8310c048d6416ba12dd836e0f4e88a15f050e755e75c7d1360d685df58320b3d",
		"clue-verify/references/decision-records.md":              "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-verify/references/durable-work-state.md":            "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-verify/references/repository-local-conventions.md":  "0a0ed3e65b14fe059b2fc1415debcc2eaffe02e20d0a0b1f9df6e81e428e2aeb",
		"clue-verify/references/review-boundary.md":               "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-verify/references/verification-checklist.md":        "29ff3d7a1be52f68f61128088027226a16ce0ef60616dce8e4a85b2994d1eaa7",
		"clue-verify/skill.md":                                    "7446aed1ce74242182fa9117d16ca506340bca30c5f91fac031e07cb9d792071",
	}},
	{Version: "0.22.0", Files: map[string]string{
		"clue-analysis/references/analysis-workflow.md":           "fbbbe4234699a4fba1db1940c8d4433a3b5e61cb828e3af053fbb6f629f3150f",
		"clue-analysis/references/decision-records.md":            "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-analysis/skill.md":                                  "15bcffac0b10e0e9d894e13bc5e5412b116d4a0e9f14a1d89ab69a0afa5cc330",
		"clue-delta/references/change-loop.md":                    "58b32c7fb48e27696373aca05e7d18cf475a86a8fcc0f68f4cd22844cb1869fe",
		"clue-delta/references/change-scope-and-tiers.md":         "8310c048d6416ba12dd836e0f4e88a15f050e755e75c7d1360d685df58320b3d",
		"clue-delta/references/decision-records.md":               "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-delta/references/durable-work-state.md":             "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-delta/references/repository-local-conventions.md":   "60267b5125f43cc5cab184a6c51dcd6a5b97356e52116f37c8355c0f58bfcdcc",
		"clue-delta/references/review-boundary.md":                "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-delta/skill.md":                                     "3681ccb8b5a07fa42f44c1b1cc2c016976a2b6708f3bc3efeefbbfc4d171983a",
		"clue-extract/mappings/madr.md":                           "ada94471063f7d76c6b4f92f6cad08fe8bade409eb6ad13177e8efae0e9ebd9e",
		"clue-extract/mappings/openspec.md":                       "f119af12d71572faa5d028e9dac99c7baf5ec05396c885c2fb47cb7dbe9f6992",
		"clue-extract/references/boundaries.md":                   "96b13b6c5be47379d05af9fda59fcb17e6cab0cffc150079d55330c2fc34aa8c",
		"clue-extract/references/decision-records.md":             "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-extract/references/durable-work-state.md":           "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-extract/references/rehearsal-before-mutation.md":    "bf7c99e91a21554257c64ec7ad58022f5a7ad7f7b7eb5b251516df62ef680590",
		"clue-extract/references/repository-local-conventions.md": "60267b5125f43cc5cab184a6c51dcd6a5b97356e52116f37c8355c0f58bfcdcc",
		"clue-extract/references/review-boundary.md":              "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-extract/references/source-mappings.md":              "8434028c8b46c95e4d524dcf9039bfae686691d4d0910c7284c34427236bd333",
		"clue-extract/references/target-contract.md":              "412e6e62f5053a65977b4ac2667ae96648ce6801d982a3b7e8f8b452e7cb0b24",
		"clue-extract/skill.md":                                   "275967e1156d879eb38e8494565db1be91313db4afc64954424d3ca9ad951b52",
		"clue-plan/references/decision-records.md":                "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-plan/references/planning-workflow.md":               "0450226aa575058af61ac89f33067628e15e1fa9b13ea339711c9165c9c1ef86",
		"clue-plan/skill.md":                                      "aea9160f945c4b8ef4ac5a8fefdf3a4660b46d8cfeeb427c90de199b6d0be4dd",
		"clue-upgrade/references/change-scope-and-tiers.md":       "8310c048d6416ba12dd836e0f4e88a15f050e755e75c7d1360d685df58320b3d",
		"clue-upgrade/references/decision-records.md":             "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-upgrade/references/durable-work-state.md":           "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-upgrade/references/repository-local-conventions.md": "60267b5125f43cc5cab184a6c51dcd6a5b97356e52116f37c8355c0f58bfcdcc",
		"clue-upgrade/references/review-boundary.md":              "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-upgrade/references/upgrade-workflow.md":             "562d179802b178620238b7db168565b2a9bd2119e7b3b7151c373232df7fe066",
		"clue-upgrade/skill.md":                                   "86a13b977f069b8e0c43dd22501d218cfd352d2763dc734f817a85868e68b37f",
		"clue-verify/references/agentic-review-loop.md":           "715da92d78480e6668ccaf8050b21f38d123e6fe52b26543a34c6f133241d62c",
		"clue-verify/references/change-scope-and-tiers.md":        "8310c048d6416ba12dd836e0f4e88a15f050e755e75c7d1360d685df58320b3d",
		"clue-verify/references/decision-records.md":              "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-verify/references/durable-work-state.md":            "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-verify/references/repository-local-conventions.md":  "60267b5125f43cc5cab184a6c51dcd6a5b97356e52116f37c8355c0f58bfcdcc",
		"clue-verify/references/review-boundary.md":               "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-verify/references/verification-checklist.md":        "29ff3d7a1be52f68f61128088027226a16ce0ef60616dce8e4a85b2994d1eaa7",
		"clue-verify/skill.md":                                    "69789a809e38a12f82d174bee1db96ce461cae9776d67a6e114687ea59dd2649",
	}},
	{Version: "0.23.0", Files: map[string]string{
		"clue-analysis/references/analysis-workflow.md":           "fbbbe4234699a4fba1db1940c8d4433a3b5e61cb828e3af053fbb6f629f3150f",
		"clue-analysis/references/decision-records.md":            "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-analysis/skill.md":                                  "9a7af55f067a2c665d0eb12838cf55e1dc203a585f086099527ee9b308d7252d",
		"clue-delta/references/change-loop.md":                    "58b32c7fb48e27696373aca05e7d18cf475a86a8fcc0f68f4cd22844cb1869fe",
		"clue-delta/references/change-scope-and-tiers.md":         "8310c048d6416ba12dd836e0f4e88a15f050e755e75c7d1360d685df58320b3d",
		"clue-delta/references/decision-records.md":               "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-delta/references/durable-work-state.md":             "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-delta/references/intent-model.md":                   "dd8393ff2932be101b68fec287d69840dd1790713d17733146d24f8c52ee3456",
		"clue-delta/references/repository-local-conventions.md":   "60267b5125f43cc5cab184a6c51dcd6a5b97356e52116f37c8355c0f58bfcdcc",
		"clue-delta/references/review-boundary.md":                "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-delta/skill.md":                                     "cec922de354e28ba307dcbbd861a492a2a65a92533deae0e032f00fe0b739cc0",
		"clue-extract/mappings/madr.md":                           "ada94471063f7d76c6b4f92f6cad08fe8bade409eb6ad13177e8efae0e9ebd9e",
		"clue-extract/mappings/openspec.md":                       "f119af12d71572faa5d028e9dac99c7baf5ec05396c885c2fb47cb7dbe9f6992",
		"clue-extract/references/boundaries.md":                   "96b13b6c5be47379d05af9fda59fcb17e6cab0cffc150079d55330c2fc34aa8c",
		"clue-extract/references/decision-records.md":             "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-extract/references/durable-work-state.md":           "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-extract/references/intent-discovery.md":             "e19ed688b2503f69d2f1647ed07674bfdabfbaddc1f3e4e57fbe64c6ee656566",
		"clue-extract/references/intent-model.md":                 "dd8393ff2932be101b68fec287d69840dd1790713d17733146d24f8c52ee3456",
		"clue-extract/references/rehearsal-before-mutation.md":    "bf7c99e91a21554257c64ec7ad58022f5a7ad7f7b7eb5b251516df62ef680590",
		"clue-extract/references/repository-local-conventions.md": "60267b5125f43cc5cab184a6c51dcd6a5b97356e52116f37c8355c0f58bfcdcc",
		"clue-extract/references/review-boundary.md":              "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-extract/references/source-mappings.md":              "8434028c8b46c95e4d524dcf9039bfae686691d4d0910c7284c34427236bd333",
		"clue-extract/references/target-contract.md":              "412e6e62f5053a65977b4ac2667ae96648ce6801d982a3b7e8f8b452e7cb0b24",
		"clue-extract/skill.md":                                   "e570a9b9ce236ad75143503d75303091127fc866c2a31a64d07cbf2a8865afed",
		"clue-plan/references/decision-records.md":                "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-plan/references/intent-discovery.md":                "e19ed688b2503f69d2f1647ed07674bfdabfbaddc1f3e4e57fbe64c6ee656566",
		"clue-plan/references/intent-model.md":                    "dd8393ff2932be101b68fec287d69840dd1790713d17733146d24f8c52ee3456",
		"clue-plan/references/planning-workflow.md":               "a1bcdc4f07843b1775e4b5c44ae1877baafd2d92cdd4f1316a5a583e9649cb8a",
		"clue-plan/skill.md":                                      "59b040b0aaacca4b586d55ba55cc3b2e768d6db0408bf400079b7388b0ec194f",
		"clue-upgrade/references/change-scope-and-tiers.md":       "8310c048d6416ba12dd836e0f4e88a15f050e755e75c7d1360d685df58320b3d",
		"clue-upgrade/references/decision-records.md":             "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-upgrade/references/durable-work-state.md":           "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-upgrade/references/repository-local-conventions.md": "60267b5125f43cc5cab184a6c51dcd6a5b97356e52116f37c8355c0f58bfcdcc",
		"clue-upgrade/references/review-boundary.md":              "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-upgrade/references/upgrade-workflow.md":             "562d179802b178620238b7db168565b2a9bd2119e7b3b7151c373232df7fe066",
		"clue-upgrade/skill.md":                                   "79091204843fd38214a3c0abac4ef1bd75e72ee7002cf15e3009baed637e7818",
		"clue-verify/references/agentic-review-loop.md":           "715da92d78480e6668ccaf8050b21f38d123e6fe52b26543a34c6f133241d62c",
		"clue-verify/references/change-scope-and-tiers.md":        "8310c048d6416ba12dd836e0f4e88a15f050e755e75c7d1360d685df58320b3d",
		"clue-verify/references/decision-records.md":              "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-verify/references/durable-work-state.md":            "bc0ebbb6230c5656b9e86a6fea0eadc795b0eb94be407223c9e83cafa3c1e688",
		"clue-verify/references/repository-local-conventions.md":  "60267b5125f43cc5cab184a6c51dcd6a5b97356e52116f37c8355c0f58bfcdcc",
		"clue-verify/references/review-boundary.md":               "07f685af0713f1be8c342cb90ed445d56b24a087661c46ea6104bae7cecadb83",
		"clue-verify/references/verification-checklist.md":        "3f26d9574f0caf46c513affdc4360616ddbc5c0e1758a9e0d49329009c19fd17",
		"clue-verify/skill.md":                                    "b5201b156dbe2c0c7ab6f57d9fccacf96a065e98b2c65fbec24a75d116446661",
	}},
	{Version: "0.24.0", Files: map[string]string{
		"clue-analysis/skill.md":               "c496c39849fd9286cb857f072f0d92929129609fe175c9edbcc6f4a7a532825c",
		"clue-delta/references/change-loop.md": "c93e076f363cc84778ee417d8a95573b24774b48ddc6cf45889fd98785c973b9",
		"clue-delta/skill.md":                  "12140ad49434629deafbdd09d3a4fd630834e6a53fd8d7b7f6833fe2c664428c",
		"clue-extract/skill.md":                "4896d029d9ea75c2f5458cf8ef0bb3d2a61bcfa83481eab93827522b33ba8b9b",
		"clue-plan/skill.md":                   "beccff8e5e82cfca5bb6cc8cd76b2e69b49cf37cd670e6ea62eb50c0217f5ac3",
		"clue-upgrade/skill.md":                "5d1ffe0388f5a1cfd68a4116fb8b986de7be199d2d0c20093f8e13fed1c12365",
		"clue-verify/skill.md":                 "dcfea127ed5c3d1540a407bdfd89f8d441779c97225b62ddd818707b62ab175f",
	}},
	{Version: "0.24.1", Files: map[string]string{
		"clue-analysis/skill.md":                        "eb1a8f0891a7dc239631e8795927683a31edc014cf02066d0b27b867c81ff3ea",
		"clue-delta/references/review-boundary.md":      "6ceaadf2ccf7a780a9f1ff498bc00847ff65cbaac890693ccc771100ae9d4661",
		"clue-delta/skill.md":                           "fa73317f1438eb677d1199aa1b8be1202352732987782de1cb9b8f00f926f0d0",
		"clue-extract/mappings/madr.md":                 "b43829b6ae8b396ae9ebabef8ab2b0e80a9ca2c6dd7b52b011904cd414bc8c94",
		"clue-extract/references/review-boundary.md":    "6ceaadf2ccf7a780a9f1ff498bc00847ff65cbaac890693ccc771100ae9d4661",
		"clue-extract/skill.md":                         "adae478a6147be8399d590d471d356fdd31bc6b5f83616e76055a1c37c89f4bc",
		"clue-plan/skill.md":                            "ea959c887d4f8a174fab2d7965064a383d99bbfde49ba4a73708f269ae4627fe",
		"clue-upgrade/references/review-boundary.md":    "6ceaadf2ccf7a780a9f1ff498bc00847ff65cbaac890693ccc771100ae9d4661",
		"clue-upgrade/references/upgrade-workflow.md":   "451531308496df921d60c437f3cad56d6195a3505668dca382a7eec44ad83d5c",
		"clue-upgrade/skill.md":                         "ef1456a45ad3ed7dabfc5674ecbd0f9113cb5c8cad94d58c22c0798de0672c2f",
		"clue-verify/references/agentic-review-loop.md": "b8c2f0aa4c73b1d7df0b61d2ae7f2fa0dfa854fde7f0f7f31e77859027f2b045",
		"clue-verify/references/review-boundary.md":     "6ceaadf2ccf7a780a9f1ff498bc00847ff65cbaac890693ccc771100ae9d4661",
		"clue-verify/skill.md":                          "65ed5645ab7af9f950bd52823bcd32f7b7648aa65e6935a82960542c37300e36",
	}},
	{Version: "0.25.0", Files: map[string]string{
		"clue-analysis/skill.md":                        "f0b892a7ed8efbbbced7dfbfe124a2c4b3b533f39474865e5b8b2a5504ec6c1a",
		"clue-delta/references/change-loop.md":          "963b90c62b1a01432b1f6d6d2a3674416135ae79ce9e7ae65daf947cb1f40d21",
		"clue-delta/references/durable-work-state.md":   "5de2b3aec581b22e3a0afdb9acaa6572c63b410e9599aa0b99a84adaa1d5ebd6",
		"clue-delta/references/intent-model.md":         "64135a25a14c18194297dca13558eca5fecfdf61dd2985f1ee7adf4608357597",
		"clue-delta/skill.md":                           "0ca2b413c9c27ec0ffed0c788fbd43fa8c8533f2699beaed7c31f3d0f716651a",
		"clue-extract/references/durable-work-state.md": "5de2b3aec581b22e3a0afdb9acaa6572c63b410e9599aa0b99a84adaa1d5ebd6",
		"clue-extract/references/intent-model.md":       "64135a25a14c18194297dca13558eca5fecfdf61dd2985f1ee7adf4608357597",
		"clue-extract/references/target-contract.md":    "adf50d5d3d8782741989b476cde0b701be73eb74f640c53260dabde8b8504f5c",
		"clue-extract/skill.md":                         "42661607e19498962388a8cf41548fd51150d8b44a687df73292dd60427c770f",
		"clue-plan/references/intent-model.md":          "64135a25a14c18194297dca13558eca5fecfdf61dd2985f1ee7adf4608357597",
		"clue-plan/references/planning-workflow.md":     "e2d43db0f52f7f1a375d8984862142920bdb989631c85d231a1033105cb9acd5",
		"clue-plan/skill.md":                            "50eae60e64f5111560be20612b0b167863e31502b1f74261f72a464160f110df",
		"clue-upgrade/references/durable-work-state.md": "5de2b3aec581b22e3a0afdb9acaa6572c63b410e9599aa0b99a84adaa1d5ebd6",
		"clue-upgrade/skill.md":                         "738642ce31efd3a04aea0495cf733b2bc2b0ec0338ad2ea6427b0539735b75ef",
		"clue-verify/references/durable-work-state.md":  "5de2b3aec581b22e3a0afdb9acaa6572c63b410e9599aa0b99a84adaa1d5ebd6",
		"clue-verify/skill.md":                          "d8be8c05ee6232b172dd5d9d86a1e140c81834e8763eb2b7c5cd800eabb0ab5e",
	}},
	{Version: "0.26.0", Files: map[string]string{
		"clue-analysis/references/analysis-workflow.md":           "fbbbe4234699a4fba1db1940c8d4433a3b5e61cb828e3af053fbb6f629f3150f",
		"clue-analysis/references/decision-records.md":            "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-analysis/skill.md":                                  "48beb60da0098ffed994ef4e7157746bf391859baba55e482cf5ef852a627140",
		"clue-delta/references/challenge-commitments.md":          "3be5dd2862fe59348f6bc79dd3a55444460d3d9ad94272f256d65e2aaea0b702",
		"clue-delta/references/change-loop.md":                    "1cd134d70cb9af422673e7180ae4f0f6d877c31ec40fc83747e10734a2b41db5",
		"clue-delta/references/change-scope-and-tiers.md":         "712a52ea8bba753f74e5c574621abaadb73130a19ad853bc23ece12d3ba8f797",
		"clue-delta/references/decision-records.md":               "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-delta/references/durable-work-state.md":             "06baa0c51d6dbbae1f6d2653892363b7b7157379d3c60477a2c72312236aa59a",
		"clue-delta/references/intent-model.md":                   "64135a25a14c18194297dca13558eca5fecfdf61dd2985f1ee7adf4608357597",
		"clue-delta/references/repository-local-conventions.md":   "60267b5125f43cc5cab184a6c51dcd6a5b97356e52116f37c8355c0f58bfcdcc",
		"clue-delta/references/review-boundary.md":                "5ddea97a7fae7faf9599d56833c1ef0bc400d7e05012680edadac95efc68c5b5",
		"clue-delta/skill.md":                                     "49ef151a4640e94aeafb76bf04f3cd36eb56d94df1a4b98d0893be2414b0be66",
		"clue-extract/mappings/madr.md":                           "b43829b6ae8b396ae9ebabef8ab2b0e80a9ca2c6dd7b52b011904cd414bc8c94",
		"clue-extract/mappings/openspec.md":                       "f119af12d71572faa5d028e9dac99c7baf5ec05396c885c2fb47cb7dbe9f6992",
		"clue-extract/references/boundaries.md":                   "96b13b6c5be47379d05af9fda59fcb17e6cab0cffc150079d55330c2fc34aa8c",
		"clue-extract/references/decision-records.md":             "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-extract/references/durable-work-state.md":           "06baa0c51d6dbbae1f6d2653892363b7b7157379d3c60477a2c72312236aa59a",
		"clue-extract/references/intent-discovery.md":             "e19ed688b2503f69d2f1647ed07674bfdabfbaddc1f3e4e57fbe64c6ee656566",
		"clue-extract/references/intent-model.md":                 "64135a25a14c18194297dca13558eca5fecfdf61dd2985f1ee7adf4608357597",
		"clue-extract/references/rehearsal-before-mutation.md":    "d2aa1c1d0cb00c51aea5b6154671b33ab61e408e93330e379d24b8e2de8d1dff",
		"clue-extract/references/repository-local-conventions.md": "60267b5125f43cc5cab184a6c51dcd6a5b97356e52116f37c8355c0f58bfcdcc",
		"clue-extract/references/review-boundary.md":              "5ddea97a7fae7faf9599d56833c1ef0bc400d7e05012680edadac95efc68c5b5",
		"clue-extract/references/source-mappings.md":              "8434028c8b46c95e4d524dcf9039bfae686691d4d0910c7284c34427236bd333",
		"clue-extract/references/target-contract.md":              "d254a2425920acc38593f4e2846f3e5749572b1f96881d3d3311cdf90fade477",
		"clue-extract/skill.md":                                   "df2381496428936048c0a7913b91301d054a318cad880594d52f3b2bd015880c",
		"clue-plan/references/challenge-commitments.md":           "3be5dd2862fe59348f6bc79dd3a55444460d3d9ad94272f256d65e2aaea0b702",
		"clue-plan/references/decision-records.md":                "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-plan/references/intent-discovery.md":                "e19ed688b2503f69d2f1647ed07674bfdabfbaddc1f3e4e57fbe64c6ee656566",
		"clue-plan/references/intent-model.md":                    "64135a25a14c18194297dca13558eca5fecfdf61dd2985f1ee7adf4608357597",
		"clue-plan/references/planning-workflow.md":               "e2d43db0f52f7f1a375d8984862142920bdb989631c85d231a1033105cb9acd5",
		"clue-plan/skill.md":                                      "79c9e177394da74d042e7bbec4f6e11cc74084fb65deb26db159b3f848090aa5",
		"clue-upgrade/references/change-scope-and-tiers.md":       "712a52ea8bba753f74e5c574621abaadb73130a19ad853bc23ece12d3ba8f797",
		"clue-upgrade/references/decision-records.md":             "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-upgrade/references/durable-work-state.md":           "06baa0c51d6dbbae1f6d2653892363b7b7157379d3c60477a2c72312236aa59a",
		"clue-upgrade/references/repository-local-conventions.md": "60267b5125f43cc5cab184a6c51dcd6a5b97356e52116f37c8355c0f58bfcdcc",
		"clue-upgrade/references/review-boundary.md":              "5ddea97a7fae7faf9599d56833c1ef0bc400d7e05012680edadac95efc68c5b5",
		"clue-upgrade/references/upgrade-workflow.md":             "451531308496df921d60c437f3cad56d6195a3505668dca382a7eec44ad83d5c",
		"clue-upgrade/skill.md":                                   "47765706f7d17541314af4f13c50a7bcd0f4234a342593eea355c9b046eb962a",
		"clue-verify/references/agentic-review-loop.md":           "534335ebf61a3accfb1db7c23140a647a0349ff189cffecbe9e6e96cb396d966",
		"clue-verify/references/change-scope-and-tiers.md":        "712a52ea8bba753f74e5c574621abaadb73130a19ad853bc23ece12d3ba8f797",
		"clue-verify/references/decision-records.md":              "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-verify/references/durable-work-state.md":            "06baa0c51d6dbbae1f6d2653892363b7b7157379d3c60477a2c72312236aa59a",
		"clue-verify/references/review-boundary.md":               "5ddea97a7fae7faf9599d56833c1ef0bc400d7e05012680edadac95efc68c5b5",
		"clue-verify/references/verification-checklist.md":        "602377b5df5c98db110cec05e71862efb9bad90815ff26669174a0edcdb31782",
		"clue-verify/skill.md":                                    "85a11a052b2482755c56e06faec2b445015ea1719d110ad9095c6977759de56d",
	}},
	{Version: "0.27.0", Files: map[string]string{
		"clue-analysis/references/analysis-workflow.md":           "fbbbe4234699a4fba1db1940c8d4433a3b5e61cb828e3af053fbb6f629f3150f",
		"clue-analysis/references/decision-records.md":            "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-analysis/skill.md":                                  "fa8e8b5f91ad04b5d191849dd00f59e3d277ae6f28bce11111ed47631365b0f8",
		"clue-delta/references/challenge-commitments.md":          "3be5dd2862fe59348f6bc79dd3a55444460d3d9ad94272f256d65e2aaea0b702",
		"clue-delta/references/change-loop.md":                    "c301f49ebfec659694390f544a8e9cc0c18097142fb2c94804e29eb6a08ebbdb",
		"clue-delta/references/change-scope-and-tiers.md":         "712a52ea8bba753f74e5c574621abaadb73130a19ad853bc23ece12d3ba8f797",
		"clue-delta/references/decision-records.md":               "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-delta/references/durable-work-state.md":             "06baa0c51d6dbbae1f6d2653892363b7b7157379d3c60477a2c72312236aa59a",
		"clue-delta/references/evidence-workflow.md":              "d806f40562ac28d4c36eeaf52c82cee5a45e579109f29d3a7a384968888277ab",
		"clue-delta/references/intent-model.md":                   "64135a25a14c18194297dca13558eca5fecfdf61dd2985f1ee7adf4608357597",
		"clue-delta/references/repository-local-conventions.md":   "60267b5125f43cc5cab184a6c51dcd6a5b97356e52116f37c8355c0f58bfcdcc",
		"clue-delta/references/review-boundary.md":                "5ddea97a7fae7faf9599d56833c1ef0bc400d7e05012680edadac95efc68c5b5",
		"clue-delta/skill.md":                                     "2fe7bc9867bc600660062f06b575cc8bc8f587f416c8367df9aa826bcafa278d",
		"clue-extract/mappings/madr.md":                           "b43829b6ae8b396ae9ebabef8ab2b0e80a9ca2c6dd7b52b011904cd414bc8c94",
		"clue-extract/mappings/openspec.md":                       "c749d111efac8c8b8087405b7bd74ab91fa88dabab17cc223842fbd46dc0fadc",
		"clue-extract/references/boundaries.md":                   "96b13b6c5be47379d05af9fda59fcb17e6cab0cffc150079d55330c2fc34aa8c",
		"clue-extract/references/decision-records.md":             "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-extract/references/durable-work-state.md":           "06baa0c51d6dbbae1f6d2653892363b7b7157379d3c60477a2c72312236aa59a",
		"clue-extract/references/evidence-workflow.md":            "d806f40562ac28d4c36eeaf52c82cee5a45e579109f29d3a7a384968888277ab",
		"clue-extract/references/intent-discovery.md":             "e19ed688b2503f69d2f1647ed07674bfdabfbaddc1f3e4e57fbe64c6ee656566",
		"clue-extract/references/intent-model.md":                 "64135a25a14c18194297dca13558eca5fecfdf61dd2985f1ee7adf4608357597",
		"clue-extract/references/rehearsal-before-mutation.md":    "d2aa1c1d0cb00c51aea5b6154671b33ab61e408e93330e379d24b8e2de8d1dff",
		"clue-extract/references/repository-local-conventions.md": "60267b5125f43cc5cab184a6c51dcd6a5b97356e52116f37c8355c0f58bfcdcc",
		"clue-extract/references/review-boundary.md":              "5ddea97a7fae7faf9599d56833c1ef0bc400d7e05012680edadac95efc68c5b5",
		"clue-extract/references/source-mappings.md":              "8434028c8b46c95e4d524dcf9039bfae686691d4d0910c7284c34427236bd333",
		"clue-extract/references/target-contract.md":              "fbf272399dad7b3fe00c72c5d0807c961190001769c02f9b7babf059c6795cd8",
		"clue-extract/skill.md":                                   "0c77fee3e14095028a10fa14fce0c280c0327e074b3a7fb4829a3f1646871129",
		"clue-plan/references/challenge-commitments.md":           "3be5dd2862fe59348f6bc79dd3a55444460d3d9ad94272f256d65e2aaea0b702",
		"clue-plan/references/decision-records.md":                "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-plan/references/intent-discovery.md":                "e19ed688b2503f69d2f1647ed07674bfdabfbaddc1f3e4e57fbe64c6ee656566",
		"clue-plan/references/intent-model.md":                    "64135a25a14c18194297dca13558eca5fecfdf61dd2985f1ee7adf4608357597",
		"clue-plan/references/planning-workflow.md":               "e2d43db0f52f7f1a375d8984862142920bdb989631c85d231a1033105cb9acd5",
		"clue-plan/skill.md":                                      "6bab3c4b6e0a292e80b670d4b5822ee1e67f69718778d566ce87053663279142",
		"clue-upgrade/references/change-scope-and-tiers.md":       "712a52ea8bba753f74e5c574621abaadb73130a19ad853bc23ece12d3ba8f797",
		"clue-upgrade/references/decision-records.md":             "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-upgrade/references/durable-work-state.md":           "06baa0c51d6dbbae1f6d2653892363b7b7157379d3c60477a2c72312236aa59a",
		"clue-upgrade/references/repository-local-conventions.md": "60267b5125f43cc5cab184a6c51dcd6a5b97356e52116f37c8355c0f58bfcdcc",
		"clue-upgrade/references/review-boundary.md":              "5ddea97a7fae7faf9599d56833c1ef0bc400d7e05012680edadac95efc68c5b5",
		"clue-upgrade/references/upgrade-workflow.md":             "451531308496df921d60c437f3cad56d6195a3505668dca382a7eec44ad83d5c",
		"clue-upgrade/skill.md":                                   "2c20e5c48f822150a50b25f7af48cc695db960720de1ae2d53c7ee3b318add6c",
		"clue-verify/references/agentic-review-loop.md":           "534335ebf61a3accfb1db7c23140a647a0349ff189cffecbe9e6e96cb396d966",
		"clue-verify/references/change-scope-and-tiers.md":        "712a52ea8bba753f74e5c574621abaadb73130a19ad853bc23ece12d3ba8f797",
		"clue-verify/references/decision-records.md":              "721814adde7949a1cea75e389ab63a40958c03f274f1ffb4582b20a6a83ddf11",
		"clue-verify/references/durable-work-state.md":            "06baa0c51d6dbbae1f6d2653892363b7b7157379d3c60477a2c72312236aa59a",
		"clue-verify/references/evidence-workflow.md":             "d806f40562ac28d4c36eeaf52c82cee5a45e579109f29d3a7a384968888277ab",
		"clue-verify/references/repository-local-conventions.md":  "60267b5125f43cc5cab184a6c51dcd6a5b97356e52116f37c8355c0f58bfcdcc",
		"clue-verify/references/review-boundary.md":               "5ddea97a7fae7faf9599d56833c1ef0bc400d7e05012680edadac95efc68c5b5",
		"clue-verify/references/verification-checklist.md":        "c7e6b9afb22507b1e220e4367ffd7e74215790dcb4c7c64c5d94b33b1d48e4e7",
		"clue-verify/skill.md":                                    "0f6d31cb32196f864611b934d0afcb8efae0a9cc8e6ff1ff2c38e1ad135b3194",
	}},
	{Version: "0.28.0", Files: map[string]string{
		"clue-analysis/references/analysis-workflow.md":           "1d229f7d6e80b5e1511fe9deb7ed33aa97507334aa2ccdbe25e6455ebcaa9db1",
		"clue-analysis/references/decision-records.md":            "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-analysis/skill.md":                                  "e9d9ab824fd9f9851dce2ef518f526c8e6f4a5d041b0033f4f3570490c41c396",
		"clue-delta/references/challenge-commitments.md":          "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-delta/references/change-loop.md":                    "5f4e8b57dfee68f89d0217be82fcc18a6030867a35ee43854b017fb7a9d906a7",
		"clue-delta/references/change-scope-and-tiers.md":         "514fcc7c96d0e674684b5a16fafb683130feba148ee47070885fb0cc9977d76d",
		"clue-delta/references/decision-records.md":               "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-delta/references/durable-work-state.md":             "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-delta/references/evidence-workflow.md":              "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-delta/references/intent-model.md":                   "f5cdfdfe236ab69b461c76dfbdaffc6fb158b1d60a3ce4340a1149b014dc3d6e",
		"clue-delta/references/repository-local-conventions.md":   "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-delta/references/review-boundary.md":                "4079b2f1c820c2c9baae1d52272ed6676048e6f789e97c8a90fc9e0631a53b4a",
		"clue-delta/skill.md":                                     "73040eea8300f95f1f966e092a555566ecdef8b80325171b38223a30d73fdc8d",
		"clue-extract/mappings/madr.md":                           "1c4e94d12d57570bba219a8c501e065a64c75e0ad59fdb1020c397a398b5b171",
		"clue-extract/mappings/openspec.md":                       "46df7709c9f4948862a2aea25eff356c4960a7ccdd45adaf58e61171e3e35e81",
		"clue-extract/references/boundaries.md":                   "f448636ca952f611a6e1569f36279d619b2c57f60f173c1f63bea539426edbdc",
		"clue-extract/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-extract/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-extract/references/evidence-workflow.md":            "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-extract/references/intent-discovery.md":             "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-extract/references/intent-model.md":                 "f5cdfdfe236ab69b461c76dfbdaffc6fb158b1d60a3ce4340a1149b014dc3d6e",
		"clue-extract/references/rehearsal-before-mutation.md":    "170889975f2619a07b37df0a94db13fcf4f46a8d0090ab01c3881a19a0b898c3",
		"clue-extract/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-extract/references/review-boundary.md":              "4079b2f1c820c2c9baae1d52272ed6676048e6f789e97c8a90fc9e0631a53b4a",
		"clue-extract/references/source-mappings.md":              "7bf1335a7dfdff5e77a5443edd25a5d0910475b929978f6d9c1a4cffac626c51",
		"clue-extract/references/target-contract.md":              "1b8900bb681eb9d9dadf7fc8dbf8d6b606fe764730c242fb22a3701e2204e332",
		"clue-extract/skill.md":                                   "a8b0fe7bbd909b9076fbaa3382cf7aacda2bd817e3b3d3075823ea1e5fd57765",
		"clue-plan/references/challenge-commitments.md":           "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-plan/references/decision-records.md":                "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-plan/references/intent-discovery.md":                "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-plan/references/intent-model.md":                    "f5cdfdfe236ab69b461c76dfbdaffc6fb158b1d60a3ce4340a1149b014dc3d6e",
		"clue-plan/references/planning-workflow.md":               "695f87d220287baa0006b3565f8a56daad912489fe39a9aba6ffad6b377d8f61",
		"clue-plan/skill.md":                                      "7d3e2190452f4dc0e89cb578b93a1f2c64c74e1d776fa9339fd65b6db928ad14",
		"clue-upgrade/references/change-scope-and-tiers.md":       "514fcc7c96d0e674684b5a16fafb683130feba148ee47070885fb0cc9977d76d",
		"clue-upgrade/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-upgrade/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-upgrade/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-upgrade/references/review-boundary.md":              "4079b2f1c820c2c9baae1d52272ed6676048e6f789e97c8a90fc9e0631a53b4a",
		"clue-upgrade/references/upgrade-workflow.md":             "a4b1fa64292e3e5c9de624d039c939aca28c60431c9d7f9cc809015561bf4c90",
		"clue-upgrade/skill.md":                                   "ee34f66da06950d59e3b5deadef2eb8815392ce32306e7eec77f1c42e79a2b93",
		"clue-verify/references/agentic-review-loop.md":           "b7bf2122702934473d3b365d7679fe524fe878b71e9e6a9990c8e777f209a36f",
		"clue-verify/references/change-scope-and-tiers.md":        "514fcc7c96d0e674684b5a16fafb683130feba148ee47070885fb0cc9977d76d",
		"clue-verify/references/decision-records.md":              "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-verify/references/durable-work-state.md":            "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-verify/references/evidence-workflow.md":             "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-verify/references/repository-local-conventions.md":  "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-verify/references/review-boundary.md":               "4079b2f1c820c2c9baae1d52272ed6676048e6f789e97c8a90fc9e0631a53b4a",
		"clue-verify/references/verification-checklist.md":        "59e8ff7fa5b63bc07f1aa6f132d055dc495028798d5e5624ca6305eaf8368845",
		"clue-verify/skill.md":                                    "194970161a32a308380b875f324d1b6dbaca487597d7b0347377d3da57070a67",
	}},
	{Version: "0.29.0", Files: map[string]string{
		"clue-analysis/references/analysis-workflow.md":           "1d229f7d6e80b5e1511fe9deb7ed33aa97507334aa2ccdbe25e6455ebcaa9db1",
		"clue-analysis/references/decision-records.md":            "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-analysis/skill.md":                                  "0288c74e74202e7820f777acd67d202445865e4d917246e017959e2281d92b14",
		"clue-delta/references/challenge-commitments.md":          "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-delta/references/change-loop.md":                    "f162109348d16b02ee3c61938d9fd5d4e344f8521c40f58a69eabfc9d9d2d296",
		"clue-delta/references/change-scope-and-tiers.md":         "514fcc7c96d0e674684b5a16fafb683130feba148ee47070885fb0cc9977d76d",
		"clue-delta/references/decision-records.md":               "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-delta/references/durable-work-state.md":             "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-delta/references/evidence-workflow.md":              "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-delta/references/intent-model.md":                   "f5cdfdfe236ab69b461c76dfbdaffc6fb158b1d60a3ce4340a1149b014dc3d6e",
		"clue-delta/references/repository-local-conventions.md":   "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-delta/references/review-boundary.md":                "859509edec4464b8152ee0a310a075312aebf681f2578f2701d0adb384a60fb5",
		"clue-delta/skill.md":                                     "a6eed271f31581204553017011fb9610ab278c9d915052623b89f338a16497a1",
		"clue-extract/mappings/madr.md":                           "1c4e94d12d57570bba219a8c501e065a64c75e0ad59fdb1020c397a398b5b171",
		"clue-extract/mappings/openspec.md":                       "46df7709c9f4948862a2aea25eff356c4960a7ccdd45adaf58e61171e3e35e81",
		"clue-extract/references/boundaries.md":                   "515f8be5346d77ce8a64e20f04b0ca18fb2c61dc619e7c9cbe2bacd271c36b5d",
		"clue-extract/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-extract/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-extract/references/evidence-workflow.md":            "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-extract/references/intent-discovery.md":             "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-extract/references/intent-model.md":                 "f5cdfdfe236ab69b461c76dfbdaffc6fb158b1d60a3ce4340a1149b014dc3d6e",
		"clue-extract/references/rehearsal-before-mutation.md":    "170889975f2619a07b37df0a94db13fcf4f46a8d0090ab01c3881a19a0b898c3",
		"clue-extract/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-extract/references/review-boundary.md":              "859509edec4464b8152ee0a310a075312aebf681f2578f2701d0adb384a60fb5",
		"clue-extract/references/source-mappings.md":              "7bf1335a7dfdff5e77a5443edd25a5d0910475b929978f6d9c1a4cffac626c51",
		"clue-extract/references/target-contract.md":              "52f5270f4b68d91871a3267b9e3012383645bf77cadcece4b70be338b4766f2d",
		"clue-extract/skill.md":                                   "637ec7917f809e78b3f0ea74d4feefa283256f62dc6ca750d20f01466927b6a9",
		"clue-plan/references/challenge-commitments.md":           "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-plan/references/decision-records.md":                "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-plan/references/intent-discovery.md":                "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-plan/references/intent-model.md":                    "f5cdfdfe236ab69b461c76dfbdaffc6fb158b1d60a3ce4340a1149b014dc3d6e",
		"clue-plan/references/planning-workflow.md":               "915782a2cf104956d8be9f16ccc26e4da83a66a77dc3397350596ceac8a19131",
		"clue-plan/skill.md":                                      "abc7d1a74e0dc634bbe3e32a628cf56df56c417f545571003a028eb1d36d66f9",
		"clue-upgrade/references/change-scope-and-tiers.md":       "514fcc7c96d0e674684b5a16fafb683130feba148ee47070885fb0cc9977d76d",
		"clue-upgrade/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-upgrade/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-upgrade/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-upgrade/references/review-boundary.md":              "859509edec4464b8152ee0a310a075312aebf681f2578f2701d0adb384a60fb5",
		"clue-upgrade/references/upgrade-workflow.md":             "a4b1fa64292e3e5c9de624d039c939aca28c60431c9d7f9cc809015561bf4c90",
		"clue-upgrade/skill.md":                                   "97c1adc5667e5388a49f2c0614ca3921870e6c37ae65007618ee4e23694457a4",
		"clue-verify/references/agentic-review-loop.md":           "b7bf2122702934473d3b365d7679fe524fe878b71e9e6a9990c8e777f209a36f",
		"clue-verify/references/change-scope-and-tiers.md":        "514fcc7c96d0e674684b5a16fafb683130feba148ee47070885fb0cc9977d76d",
		"clue-verify/references/decision-records.md":              "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-verify/references/durable-work-state.md":            "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-verify/references/evidence-workflow.md":             "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-verify/references/repository-local-conventions.md":  "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-verify/references/review-boundary.md":               "859509edec4464b8152ee0a310a075312aebf681f2578f2701d0adb384a60fb5",
		"clue-verify/references/verification-checklist.md":        "bfee5ced0598a73f6e7d0c546a57013de677c853d3829e08dfa79f13d602f391",
		"clue-verify/skill.md":                                    "892da14c274f60a8e054aae56ff2c927978505b1a64440ed0d9e5f78388d362c",
	}},
	{Version: "0.30.0", Files: map[string]string{
		"clue-analysis/references/analysis-workflow.md":           "1d229f7d6e80b5e1511fe9deb7ed33aa97507334aa2ccdbe25e6455ebcaa9db1",
		"clue-analysis/references/decision-records.md":            "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-analysis/skill.md":                                  "8d5ca456173bfaa59cf447d73f30d9f2c6697449eec28c557c2f8b74c6425484",
		"clue-delta/references/challenge-commitments.md":          "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-delta/references/change-loop.md":                    "053b346c7bd81dbf449c18cdbb5fd5b3cf0df70b284d5986b2c7bda860ac4d91",
		"clue-delta/references/change-scope-and-tiers.md":         "514fcc7c96d0e674684b5a16fafb683130feba148ee47070885fb0cc9977d76d",
		"clue-delta/references/decision-records.md":               "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-delta/references/durable-work-state.md":             "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-delta/references/evidence-workflow.md":              "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-delta/references/intent-model.md":                   "f5cdfdfe236ab69b461c76dfbdaffc6fb158b1d60a3ce4340a1149b014dc3d6e",
		"clue-delta/references/repository-local-conventions.md":   "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-delta/references/review-boundary.md":                "42698fdd225c783e97c421fbd957518891131f95888963eee7a069990cca3694",
		"clue-delta/skill.md":                                     "105926d8c49b26cba92bea8f300cacea468cca1b36aea7bcfbff4c97fc5a7013",
		"clue-extract/mappings/madr.md":                           "1c4e94d12d57570bba219a8c501e065a64c75e0ad59fdb1020c397a398b5b171",
		"clue-extract/mappings/openspec.md":                       "46df7709c9f4948862a2aea25eff356c4960a7ccdd45adaf58e61171e3e35e81",
		"clue-extract/references/boundaries.md":                   "cc14586bc374b17b8cd0aa06e278d67c42d31a644758b9768d09f7ff632194fb",
		"clue-extract/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-extract/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-extract/references/evidence-workflow.md":            "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-extract/references/intent-discovery.md":             "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-extract/references/intent-model.md":                 "f5cdfdfe236ab69b461c76dfbdaffc6fb158b1d60a3ce4340a1149b014dc3d6e",
		"clue-extract/references/rehearsal-before-mutation.md":    "170889975f2619a07b37df0a94db13fcf4f46a8d0090ab01c3881a19a0b898c3",
		"clue-extract/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-extract/references/review-boundary.md":              "42698fdd225c783e97c421fbd957518891131f95888963eee7a069990cca3694",
		"clue-extract/references/source-mappings.md":              "7bf1335a7dfdff5e77a5443edd25a5d0910475b929978f6d9c1a4cffac626c51",
		"clue-extract/references/target-contract.md":              "52f5270f4b68d91871a3267b9e3012383645bf77cadcece4b70be338b4766f2d",
		"clue-extract/skill.md":                                   "69ac419ca80488461b4d64070dc97eaca0462e6a8612b2f92f5c61be08fa9bf5",
		"clue-plan/references/challenge-commitments.md":           "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-plan/references/decision-records.md":                "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-plan/references/intent-discovery.md":                "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-plan/references/intent-model.md":                    "f5cdfdfe236ab69b461c76dfbdaffc6fb158b1d60a3ce4340a1149b014dc3d6e",
		"clue-plan/references/planning-workflow.md":               "4aba612150bad990288319fa8dbf899407fbbdea06aad1a553f1627ce3a6226d",
		"clue-plan/skill.md":                                      "28095a562373a3062c2c0abe3e1683ca76e151ae8d1663dd825c77fa499881be",
		"clue-upgrade/references/change-scope-and-tiers.md":       "514fcc7c96d0e674684b5a16fafb683130feba148ee47070885fb0cc9977d76d",
		"clue-upgrade/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-upgrade/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-upgrade/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-upgrade/references/review-boundary.md":              "42698fdd225c783e97c421fbd957518891131f95888963eee7a069990cca3694",
		"clue-upgrade/references/upgrade-workflow.md":             "a4b1fa64292e3e5c9de624d039c939aca28c60431c9d7f9cc809015561bf4c90",
		"clue-upgrade/skill.md":                                   "bad2cffb958acabbfbe8f4b659ad6026d40fadc5c1a289f3d482d2b7db5508be",
		"clue-verify/references/agentic-review-loop.md":           "b7bf2122702934473d3b365d7679fe524fe878b71e9e6a9990c8e777f209a36f",
		"clue-verify/references/change-scope-and-tiers.md":        "514fcc7c96d0e674684b5a16fafb683130feba148ee47070885fb0cc9977d76d",
		"clue-verify/references/decision-records.md":              "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-verify/references/durable-work-state.md":            "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-verify/references/evidence-workflow.md":             "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-verify/references/repository-local-conventions.md":  "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-verify/references/review-boundary.md":               "42698fdd225c783e97c421fbd957518891131f95888963eee7a069990cca3694",
		"clue-verify/references/verification-checklist.md":        "946fd79db2441049c733b79fc6720a4fbc0af5331d014e4498e2473a9d3ef68e",
		"clue-verify/skill.md":                                    "e36d9cf5537b29b557816f1dd9770961f419d6816ef3e1443f52de39cd375b7c",
	}},
	{Version: "0.31.0", Files: map[string]string{
		"clue-analysis/references/analysis-workflow.md":           "1d229f7d6e80b5e1511fe9deb7ed33aa97507334aa2ccdbe25e6455ebcaa9db1",
		"clue-analysis/references/decision-records.md":            "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-analysis/references/readable-references.md":         "29b82b04e4d2a2ed5ed8207f8b4cb06e55bf7e553b3612dfd3f20d02717a2f8f",
		"clue-analysis/skill.md":                                  "0d2cb57c1bb838b8782c25a475b59570d27ac3c236529e2174c2896f016e0b75",
		"clue-delta/references/challenge-commitments.md":          "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-delta/references/change-loop.md":                    "053b346c7bd81dbf449c18cdbb5fd5b3cf0df70b284d5986b2c7bda860ac4d91",
		"clue-delta/references/change-scope-and-tiers.md":         "514fcc7c96d0e674684b5a16fafb683130feba148ee47070885fb0cc9977d76d",
		"clue-delta/references/decision-records.md":               "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-delta/references/durable-work-state.md":             "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-delta/references/evidence-workflow.md":              "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-delta/references/intent-model.md":                   "f5cdfdfe236ab69b461c76dfbdaffc6fb158b1d60a3ce4340a1149b014dc3d6e",
		"clue-delta/references/readable-references.md":            "29b82b04e4d2a2ed5ed8207f8b4cb06e55bf7e553b3612dfd3f20d02717a2f8f",
		"clue-delta/references/repository-local-conventions.md":   "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-delta/references/review-boundary.md":                "940b97e6fccad8f3c317118107571ba413c318e1cffae77c1bb3c58d2f0770ad",
		"clue-delta/skill.md":                                     "68479cb1929054522c2183164b7e03d34ea14fa62e113f38b1f86a2d1090e1ea",
		"clue-extract/mappings/madr.md":                           "1c4e94d12d57570bba219a8c501e065a64c75e0ad59fdb1020c397a398b5b171",
		"clue-extract/mappings/openspec.md":                       "46df7709c9f4948862a2aea25eff356c4960a7ccdd45adaf58e61171e3e35e81",
		"clue-extract/references/boundaries.md":                   "cc14586bc374b17b8cd0aa06e278d67c42d31a644758b9768d09f7ff632194fb",
		"clue-extract/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-extract/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-extract/references/evidence-workflow.md":            "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-extract/references/intent-discovery.md":             "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-extract/references/intent-model.md":                 "f5cdfdfe236ab69b461c76dfbdaffc6fb158b1d60a3ce4340a1149b014dc3d6e",
		"clue-extract/references/readable-references.md":          "29b82b04e4d2a2ed5ed8207f8b4cb06e55bf7e553b3612dfd3f20d02717a2f8f",
		"clue-extract/references/rehearsal-before-mutation.md":    "170889975f2619a07b37df0a94db13fcf4f46a8d0090ab01c3881a19a0b898c3",
		"clue-extract/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-extract/references/review-boundary.md":              "940b97e6fccad8f3c317118107571ba413c318e1cffae77c1bb3c58d2f0770ad",
		"clue-extract/references/source-mappings.md":              "7bf1335a7dfdff5e77a5443edd25a5d0910475b929978f6d9c1a4cffac626c51",
		"clue-extract/references/target-contract.md":              "52f5270f4b68d91871a3267b9e3012383645bf77cadcece4b70be338b4766f2d",
		"clue-extract/skill.md":                                   "2a62869da53be8e3ac9e5c0e3d6706623b532861b796ab8fbc167708a4a10d5f",
		"clue-plan/references/challenge-commitments.md":           "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-plan/references/decision-records.md":                "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-plan/references/intent-discovery.md":                "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-plan/references/intent-model.md":                    "f5cdfdfe236ab69b461c76dfbdaffc6fb158b1d60a3ce4340a1149b014dc3d6e",
		"clue-plan/references/planning-workflow.md":               "4aba612150bad990288319fa8dbf899407fbbdea06aad1a553f1627ce3a6226d",
		"clue-plan/references/readable-references.md":             "29b82b04e4d2a2ed5ed8207f8b4cb06e55bf7e553b3612dfd3f20d02717a2f8f",
		"clue-plan/skill.md":                                      "8381a44112dafe688fb399c22bc0c4c3712c1b11651dc28c42984046e8487a26",
		"clue-upgrade/references/change-scope-and-tiers.md":       "514fcc7c96d0e674684b5a16fafb683130feba148ee47070885fb0cc9977d76d",
		"clue-upgrade/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-upgrade/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-upgrade/references/readable-references.md":          "29b82b04e4d2a2ed5ed8207f8b4cb06e55bf7e553b3612dfd3f20d02717a2f8f",
		"clue-upgrade/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-upgrade/references/review-boundary.md":              "940b97e6fccad8f3c317118107571ba413c318e1cffae77c1bb3c58d2f0770ad",
		"clue-upgrade/references/upgrade-workflow.md":             "a4b1fa64292e3e5c9de624d039c939aca28c60431c9d7f9cc809015561bf4c90",
		"clue-upgrade/skill.md":                                   "1a8b60ee5739fee7ebf12b94324248f60db67d97a5879ad030ffb31c8006fbf6",
		"clue-verify/references/agentic-review-loop.md":           "b7bf2122702934473d3b365d7679fe524fe878b71e9e6a9990c8e777f209a36f",
		"clue-verify/references/change-scope-and-tiers.md":        "514fcc7c96d0e674684b5a16fafb683130feba148ee47070885fb0cc9977d76d",
		"clue-verify/references/decision-records.md":              "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-verify/references/durable-work-state.md":            "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-verify/references/evidence-workflow.md":             "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-verify/references/readable-references.md":           "29b82b04e4d2a2ed5ed8207f8b4cb06e55bf7e553b3612dfd3f20d02717a2f8f",
		"clue-verify/references/repository-local-conventions.md":  "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-verify/references/review-boundary.md":               "940b97e6fccad8f3c317118107571ba413c318e1cffae77c1bb3c58d2f0770ad",
		"clue-verify/references/verification-checklist.md":        "946fd79db2441049c733b79fc6720a4fbc0af5331d014e4498e2473a9d3ef68e",
		"clue-verify/skill.md":                                    "afe83beb181a001c0aaccf459873055a4fb57e367a48838c8829586957d9d763",
	}},
	{Version: "0.32.0", Files: map[string]string{
		"clue-analysis/references/analysis-workflow.md":           "1d229f7d6e80b5e1511fe9deb7ed33aa97507334aa2ccdbe25e6455ebcaa9db1",
		"clue-analysis/references/decision-records.md":            "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-analysis/references/readable-references.md":         "e66f08432d65e429190c17e236b36a5615dd9ea1f9ef41c03cdded48d265fc03",
		"clue-analysis/skill.md":                                  "aa8c3de42fcc1f0ea678937b611a574dc62abf1d6c1a16aa04ea4a04cab2f9e2",
		"clue-delta/references/challenge-commitments.md":          "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-delta/references/change-loop.md":                    "e78d3317803c0513743e7f9a092943f2ac42120ae218824bb01825d6296841cf",
		"clue-delta/references/change-scope-and-tiers.md":         "514fcc7c96d0e674684b5a16fafb683130feba148ee47070885fb0cc9977d76d",
		"clue-delta/references/decision-records.md":               "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-delta/references/durable-work-state.md":             "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-delta/references/evidence-workflow.md":              "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-delta/references/intent-model.md":                   "f5cdfdfe236ab69b461c76dfbdaffc6fb158b1d60a3ce4340a1149b014dc3d6e",
		"clue-delta/references/readable-references.md":            "e66f08432d65e429190c17e236b36a5615dd9ea1f9ef41c03cdded48d265fc03",
		"clue-delta/references/repository-local-conventions.md":   "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-delta/references/review-boundary.md":                "d04ace48fd4e81845358c9110041727a25f1de0ef0a77a38e6c47ea2ed7e3f9c",
		"clue-delta/skill.md":                                     "2198398a29b25b97489321e17137c2a9ebe2c00d30149ee43bea8b8d0c661e5f",
		"clue-extract/mappings/madr.md":                           "1c4e94d12d57570bba219a8c501e065a64c75e0ad59fdb1020c397a398b5b171",
		"clue-extract/mappings/openspec.md":                       "46df7709c9f4948862a2aea25eff356c4960a7ccdd45adaf58e61171e3e35e81",
		"clue-extract/references/boundaries.md":                   "cc14586bc374b17b8cd0aa06e278d67c42d31a644758b9768d09f7ff632194fb",
		"clue-extract/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-extract/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-extract/references/evidence-workflow.md":            "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-extract/references/intent-discovery.md":             "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-extract/references/intent-model.md":                 "f5cdfdfe236ab69b461c76dfbdaffc6fb158b1d60a3ce4340a1149b014dc3d6e",
		"clue-extract/references/readable-references.md":          "e66f08432d65e429190c17e236b36a5615dd9ea1f9ef41c03cdded48d265fc03",
		"clue-extract/references/rehearsal-before-mutation.md":    "170889975f2619a07b37df0a94db13fcf4f46a8d0090ab01c3881a19a0b898c3",
		"clue-extract/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-extract/references/review-boundary.md":              "d04ace48fd4e81845358c9110041727a25f1de0ef0a77a38e6c47ea2ed7e3f9c",
		"clue-extract/references/source-mappings.md":              "7bf1335a7dfdff5e77a5443edd25a5d0910475b929978f6d9c1a4cffac626c51",
		"clue-extract/references/target-contract.md":              "52f5270f4b68d91871a3267b9e3012383645bf77cadcece4b70be338b4766f2d",
		"clue-extract/skill.md":                                   "dc000525f6b4e08533babe964fb60fd7af7f0f7f96e358d8bdcf6e685487fd4c",
		"clue-plan/references/challenge-commitments.md":           "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-plan/references/decision-records.md":                "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-plan/references/intent-discovery.md":                "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-plan/references/intent-model.md":                    "f5cdfdfe236ab69b461c76dfbdaffc6fb158b1d60a3ce4340a1149b014dc3d6e",
		"clue-plan/references/planning-workflow.md":               "4aba612150bad990288319fa8dbf899407fbbdea06aad1a553f1627ce3a6226d",
		"clue-plan/references/readable-references.md":             "e66f08432d65e429190c17e236b36a5615dd9ea1f9ef41c03cdded48d265fc03",
		"clue-plan/skill.md":                                      "4329695081602cd903e926493e6f9d965fd4ea38bf29c852a672391416831200",
		"clue-upgrade/references/change-scope-and-tiers.md":       "514fcc7c96d0e674684b5a16fafb683130feba148ee47070885fb0cc9977d76d",
		"clue-upgrade/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-upgrade/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-upgrade/references/readable-references.md":          "e66f08432d65e429190c17e236b36a5615dd9ea1f9ef41c03cdded48d265fc03",
		"clue-upgrade/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-upgrade/references/review-boundary.md":              "d04ace48fd4e81845358c9110041727a25f1de0ef0a77a38e6c47ea2ed7e3f9c",
		"clue-upgrade/references/upgrade-workflow.md":             "a4b1fa64292e3e5c9de624d039c939aca28c60431c9d7f9cc809015561bf4c90",
		"clue-upgrade/skill.md":                                   "3ca930b31b7d88ef2e8d4aa9ddd7edc2b3bafd2ebe920541bc07f77a272f6ce0",
		"clue-verify/references/agentic-review-loop.md":           "7b2d71fffb2f24683e6ab9ec24a8af526ffa9fcbf4977b8320b45ce7feb964eb",
		"clue-verify/references/change-scope-and-tiers.md":        "514fcc7c96d0e674684b5a16fafb683130feba148ee47070885fb0cc9977d76d",
		"clue-verify/references/decision-records.md":              "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-verify/references/durable-work-state.md":            "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-verify/references/evidence-workflow.md":             "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-verify/references/readable-references.md":           "e66f08432d65e429190c17e236b36a5615dd9ea1f9ef41c03cdded48d265fc03",
		"clue-verify/references/repository-local-conventions.md":  "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-verify/references/review-boundary.md":               "d04ace48fd4e81845358c9110041727a25f1de0ef0a77a38e6c47ea2ed7e3f9c",
		"clue-verify/references/verification-checklist.md":        "757ac52876ca225fd3b6f86e797a318c4be0c4c1ec6ac73bf28eab4e0ec1a209",
		"clue-verify/skill.md":                                    "0f94f261567934e9da3489a81d1869a29c07ed073e45079d8d99bd4d2fc8b4dc",
	}},
	{Version: "0.33.0", Files: map[string]string{
		"clue-analysis/references/analysis-workflow.md":           "1d229f7d6e80b5e1511fe9deb7ed33aa97507334aa2ccdbe25e6455ebcaa9db1",
		"clue-analysis/references/decision-records.md":            "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-analysis/references/readable-references.md":         "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-analysis/skill.md":                                  "aecc232f897de9eb4248965f782a2bacb2e88ee739dae37e61eb369101b2016c",
		"clue-delta/references/challenge-commitments.md":          "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-delta/references/change-loop.md":                    "cfa71a74fbaeee1036aa6caa4baf77db2706c6ad7eec128fa401a284af8f1f9e",
		"clue-delta/references/change-scope-and-tiers.md":         "4aa3179cd0ae02218bae98e67c5b8d71116ee2e14ba2ff3e5db4d9c90597edc7",
		"clue-delta/references/decision-records.md":               "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-delta/references/durable-work-state.md":             "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-delta/references/evidence-workflow.md":              "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-delta/references/intent-model.md":                   "2037f513818b6339191019ece48a44d6b95fb206fa8bfc89325f69333ed1b85a",
		"clue-delta/references/readable-references.md":            "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-delta/references/repository-local-conventions.md":   "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-delta/references/review-boundary.md":                "f9ea0c0c1724bb5322d8bffddb0f19878d95bfe0a7f247408e83837626f08f24",
		"clue-delta/skill.md":                                     "da545e4568e556fa674408b5cd3b64565a316681f687d818f53f6a4e0332b84c",
		"clue-extract/mappings/madr.md":                           "1c4e94d12d57570bba219a8c501e065a64c75e0ad59fdb1020c397a398b5b171",
		"clue-extract/mappings/openspec.md":                       "46df7709c9f4948862a2aea25eff356c4960a7ccdd45adaf58e61171e3e35e81",
		"clue-extract/references/boundaries.md":                   "cc14586bc374b17b8cd0aa06e278d67c42d31a644758b9768d09f7ff632194fb",
		"clue-extract/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-extract/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-extract/references/evidence-workflow.md":            "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-extract/references/intent-discovery.md":             "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-extract/references/intent-model.md":                 "2037f513818b6339191019ece48a44d6b95fb206fa8bfc89325f69333ed1b85a",
		"clue-extract/references/readable-references.md":          "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-extract/references/rehearsal-before-mutation.md":    "170889975f2619a07b37df0a94db13fcf4f46a8d0090ab01c3881a19a0b898c3",
		"clue-extract/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-extract/references/review-boundary.md":              "f9ea0c0c1724bb5322d8bffddb0f19878d95bfe0a7f247408e83837626f08f24",
		"clue-extract/references/source-mappings.md":              "7bf1335a7dfdff5e77a5443edd25a5d0910475b929978f6d9c1a4cffac626c51",
		"clue-extract/references/target-contract.md":              "207951ed6b3ed2086e28c24dcd2d72bf4db924eff4ef109b5a2c4e40355f8e1c",
		"clue-extract/skill.md":                                   "07e86a341d500cde02468baae81cd8d420f3c7bcdc4ca31dc23ca0799e62580a",
		"clue-plan/references/challenge-commitments.md":           "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-plan/references/decision-records.md":                "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-plan/references/intent-discovery.md":                "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-plan/references/intent-model.md":                    "2037f513818b6339191019ece48a44d6b95fb206fa8bfc89325f69333ed1b85a",
		"clue-plan/references/planning-workflow.md":               "4aba612150bad990288319fa8dbf899407fbbdea06aad1a553f1627ce3a6226d",
		"clue-plan/references/readable-references.md":             "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-plan/skill.md":                                      "4c3709190edf149f571f5e28fbf7f03aefd7b8c8486547bd31d4318ed1eead5e",
		"clue-upgrade/references/change-scope-and-tiers.md":       "4aa3179cd0ae02218bae98e67c5b8d71116ee2e14ba2ff3e5db4d9c90597edc7",
		"clue-upgrade/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-upgrade/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-upgrade/references/readable-references.md":          "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-upgrade/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-upgrade/references/review-boundary.md":              "f9ea0c0c1724bb5322d8bffddb0f19878d95bfe0a7f247408e83837626f08f24",
		"clue-upgrade/references/upgrade-workflow.md":             "8677992cb4a6b55ead48f5f15607b556c2bcfc196cda2b8347459c095f665936",
		"clue-upgrade/skill.md":                                   "80d665900d6ab7030ae09511732c765b4ed3bf8b7b99a05ccb0dd90e5b547a9e",
		"clue-verify/references/agentic-review-loop.md":           "c6be79d92c5add58514bb980aa5e4480103ec46e62ccb6e80562528e538b9991",
		"clue-verify/references/change-scope-and-tiers.md":        "4aa3179cd0ae02218bae98e67c5b8d71116ee2e14ba2ff3e5db4d9c90597edc7",
		"clue-verify/references/decision-records.md":              "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-verify/references/durable-work-state.md":            "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-verify/references/evidence-workflow.md":             "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-verify/references/readable-references.md":           "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-verify/references/repository-local-conventions.md":  "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-verify/references/review-boundary.md":               "f9ea0c0c1724bb5322d8bffddb0f19878d95bfe0a7f247408e83837626f08f24",
		"clue-verify/references/verification-checklist.md":        "f07fa3ee6ad64716149923717eaba5fb9b398b8abf92a1e39db62fb0ec95bc70",
		"clue-verify/skill.md":                                    "7a77cf2981f15115b5756c9bcb2b6cf60c2862f971b7ec98888a1cd740a766dc",
	}},
	{Version: "0.33.1", Files: map[string]string{
		"clue-analysis/references/analysis-workflow.md":           "1d229f7d6e80b5e1511fe9deb7ed33aa97507334aa2ccdbe25e6455ebcaa9db1",
		"clue-analysis/references/decision-records.md":            "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-analysis/references/readable-references.md":         "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-analysis/skill.md":                                  "dd314849b09efd60bc0bfd6fb9a2557867f43ca6f7fc4fe04fb5da9b3f5b315e",
		"clue-delta/references/challenge-commitments.md":          "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-delta/references/change-loop.md":                    "cfa71a74fbaeee1036aa6caa4baf77db2706c6ad7eec128fa401a284af8f1f9e",
		"clue-delta/references/change-scope-and-tiers.md":         "4aa3179cd0ae02218bae98e67c5b8d71116ee2e14ba2ff3e5db4d9c90597edc7",
		"clue-delta/references/decision-records.md":               "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-delta/references/durable-work-state.md":             "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-delta/references/evidence-workflow.md":              "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-delta/references/intent-model.md":                   "2037f513818b6339191019ece48a44d6b95fb206fa8bfc89325f69333ed1b85a",
		"clue-delta/references/readable-references.md":            "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-delta/references/repository-local-conventions.md":   "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-delta/references/review-boundary.md":                "f9ea0c0c1724bb5322d8bffddb0f19878d95bfe0a7f247408e83837626f08f24",
		"clue-delta/skill.md":                                     "28a90205ea87c5b3441052b47024d75ead35a4f03e5eae26c9d0ab7b9cd8eb9d",
		"clue-extract/mappings/madr.md":                           "1c4e94d12d57570bba219a8c501e065a64c75e0ad59fdb1020c397a398b5b171",
		"clue-extract/mappings/openspec.md":                       "46df7709c9f4948862a2aea25eff356c4960a7ccdd45adaf58e61171e3e35e81",
		"clue-extract/references/boundaries.md":                   "cc14586bc374b17b8cd0aa06e278d67c42d31a644758b9768d09f7ff632194fb",
		"clue-extract/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-extract/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-extract/references/evidence-workflow.md":            "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-extract/references/intent-discovery.md":             "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-extract/references/intent-model.md":                 "2037f513818b6339191019ece48a44d6b95fb206fa8bfc89325f69333ed1b85a",
		"clue-extract/references/readable-references.md":          "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-extract/references/rehearsal-before-mutation.md":    "170889975f2619a07b37df0a94db13fcf4f46a8d0090ab01c3881a19a0b898c3",
		"clue-extract/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-extract/references/review-boundary.md":              "f9ea0c0c1724bb5322d8bffddb0f19878d95bfe0a7f247408e83837626f08f24",
		"clue-extract/references/source-mappings.md":              "7bf1335a7dfdff5e77a5443edd25a5d0910475b929978f6d9c1a4cffac626c51",
		"clue-extract/references/target-contract.md":              "207951ed6b3ed2086e28c24dcd2d72bf4db924eff4ef109b5a2c4e40355f8e1c",
		"clue-extract/skill.md":                                   "81b42c99e30bc131cf3e02a54f4e74f0b2570683e00d54cfb15b62b65754376c",
		"clue-plan/references/challenge-commitments.md":           "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-plan/references/decision-records.md":                "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-plan/references/intent-discovery.md":                "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-plan/references/intent-model.md":                    "2037f513818b6339191019ece48a44d6b95fb206fa8bfc89325f69333ed1b85a",
		"clue-plan/references/planning-workflow.md":               "4aba612150bad990288319fa8dbf899407fbbdea06aad1a553f1627ce3a6226d",
		"clue-plan/references/readable-references.md":             "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-plan/skill.md":                                      "de44ee0342100a2b7c4e01152250c6b02ade6a4c92249af2681361fd35d079f7",
		"clue-upgrade/references/change-scope-and-tiers.md":       "4aa3179cd0ae02218bae98e67c5b8d71116ee2e14ba2ff3e5db4d9c90597edc7",
		"clue-upgrade/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-upgrade/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-upgrade/references/readable-references.md":          "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-upgrade/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-upgrade/references/review-boundary.md":              "f9ea0c0c1724bb5322d8bffddb0f19878d95bfe0a7f247408e83837626f08f24",
		"clue-upgrade/references/upgrade-workflow.md":             "8677992cb4a6b55ead48f5f15607b556c2bcfc196cda2b8347459c095f665936",
		"clue-upgrade/skill.md":                                   "14f46c75d42b72fc162dff7e329565ca97cbaa2297ca2d5b2f3f9b2abaf08caf",
		"clue-verify/references/agentic-review-loop.md":           "c6be79d92c5add58514bb980aa5e4480103ec46e62ccb6e80562528e538b9991",
		"clue-verify/references/change-scope-and-tiers.md":        "4aa3179cd0ae02218bae98e67c5b8d71116ee2e14ba2ff3e5db4d9c90597edc7",
		"clue-verify/references/decision-records.md":              "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-verify/references/durable-work-state.md":            "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-verify/references/evidence-workflow.md":             "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-verify/references/readable-references.md":           "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-verify/references/repository-local-conventions.md":  "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-verify/references/review-boundary.md":               "f9ea0c0c1724bb5322d8bffddb0f19878d95bfe0a7f247408e83837626f08f24",
		"clue-verify/references/verification-checklist.md":        "f07fa3ee6ad64716149923717eaba5fb9b398b8abf92a1e39db62fb0ec95bc70",
		"clue-verify/skill.md":                                    "a838ea1be29e63f89e0d139ef92e51f1272df2c6001de5684d75f6e81f52b495",
	}},
	{Version: "0.34.0", Files: map[string]string{
		"clue-analysis/references/analysis-workflow.md":           "1d229f7d6e80b5e1511fe9deb7ed33aa97507334aa2ccdbe25e6455ebcaa9db1",
		"clue-analysis/references/decision-records.md":            "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-analysis/references/readable-references.md":         "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-analysis/skill.md":                                  "84c95bb9940c513b7f435ef4ca42934eb47493b5d6bc5758f367d3ae4bc00519",
		"clue-delta/references/challenge-commitments.md":          "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-delta/references/change-loop.md":                    "cfa71a74fbaeee1036aa6caa4baf77db2706c6ad7eec128fa401a284af8f1f9e",
		"clue-delta/references/change-scope-and-tiers.md":         "4aa3179cd0ae02218bae98e67c5b8d71116ee2e14ba2ff3e5db4d9c90597edc7",
		"clue-delta/references/decision-records.md":               "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-delta/references/durable-work-state.md":             "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-delta/references/evidence-workflow.md":              "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-delta/references/intent-model.md":                   "2037f513818b6339191019ece48a44d6b95fb206fa8bfc89325f69333ed1b85a",
		"clue-delta/references/readable-references.md":            "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-delta/references/repository-local-conventions.md":   "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-delta/references/review-boundary.md":                "f9ea0c0c1724bb5322d8bffddb0f19878d95bfe0a7f247408e83837626f08f24",
		"clue-delta/skill.md":                                     "5c180ab9f081eab8beef0f74688d351ba99444a8f2d3949f58bced43132a8048",
		"clue-extract/mappings/madr.md":                           "1c4e94d12d57570bba219a8c501e065a64c75e0ad59fdb1020c397a398b5b171",
		"clue-extract/mappings/openspec.md":                       "46df7709c9f4948862a2aea25eff356c4960a7ccdd45adaf58e61171e3e35e81",
		"clue-extract/references/boundaries.md":                   "cc14586bc374b17b8cd0aa06e278d67c42d31a644758b9768d09f7ff632194fb",
		"clue-extract/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-extract/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-extract/references/evidence-workflow.md":            "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-extract/references/intent-discovery.md":             "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-extract/references/intent-model.md":                 "2037f513818b6339191019ece48a44d6b95fb206fa8bfc89325f69333ed1b85a",
		"clue-extract/references/readable-references.md":          "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-extract/references/rehearsal-before-mutation.md":    "170889975f2619a07b37df0a94db13fcf4f46a8d0090ab01c3881a19a0b898c3",
		"clue-extract/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-extract/references/review-boundary.md":              "f9ea0c0c1724bb5322d8bffddb0f19878d95bfe0a7f247408e83837626f08f24",
		"clue-extract/references/source-mappings.md":              "7bf1335a7dfdff5e77a5443edd25a5d0910475b929978f6d9c1a4cffac626c51",
		"clue-extract/references/target-contract.md":              "207951ed6b3ed2086e28c24dcd2d72bf4db924eff4ef109b5a2c4e40355f8e1c",
		"clue-extract/skill.md":                                   "11355686e5466191845f67f047d3c52ede08d3424a350397f1d7f1309a274dee",
		"clue-plan/references/challenge-commitments.md":           "53127f091b79375dd63359aad34c82ec2e8abb5197c99202fe79a83dc187c4d3",
		"clue-plan/references/decision-records.md":                "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-plan/references/intent-discovery.md":                "aa4c7bf100538c4456cacc0740521ae5642ae0b50da4bd29fa35221f7629a529",
		"clue-plan/references/intent-model.md":                    "2037f513818b6339191019ece48a44d6b95fb206fa8bfc89325f69333ed1b85a",
		"clue-plan/references/planning-workflow.md":               "4aba612150bad990288319fa8dbf899407fbbdea06aad1a553f1627ce3a6226d",
		"clue-plan/references/readable-references.md":             "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-plan/skill.md":                                      "0733f51c551cd4bbb5ac721bf5f1fabb1c7a3dbf7b4bb7f90e3b9982e1269f76",
		"clue-upgrade/references/change-scope-and-tiers.md":       "4aa3179cd0ae02218bae98e67c5b8d71116ee2e14ba2ff3e5db4d9c90597edc7",
		"clue-upgrade/references/decision-records.md":             "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-upgrade/references/durable-work-state.md":           "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-upgrade/references/readable-references.md":          "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-upgrade/references/repository-local-conventions.md": "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-upgrade/references/review-boundary.md":              "f9ea0c0c1724bb5322d8bffddb0f19878d95bfe0a7f247408e83837626f08f24",
		"clue-upgrade/references/upgrade-workflow.md":             "8677992cb4a6b55ead48f5f15607b556c2bcfc196cda2b8347459c095f665936",
		"clue-upgrade/skill.md":                                   "8513a9559ef31e36fe5049ccc1182bbc8660be31a8dd17698d55f6e061dfe74f",
		"clue-verify/references/agentic-review-loop.md":           "c6be79d92c5add58514bb980aa5e4480103ec46e62ccb6e80562528e538b9991",
		"clue-verify/references/change-scope-and-tiers.md":        "4aa3179cd0ae02218bae98e67c5b8d71116ee2e14ba2ff3e5db4d9c90597edc7",
		"clue-verify/references/decision-records.md":              "02669201278833fadda680105c68a0584da9fa4929c1cc776d953e7bb301e69c",
		"clue-verify/references/durable-work-state.md":            "10e3e62953ae2a960430dd91ff5b959b9e5979e5071bd0f3b941c090ba94c67e",
		"clue-verify/references/evidence-workflow.md":             "11b5acee65acfff4ff7ba0aee29b1e188d660f41ff4f2eab6282089a14c08d7e",
		"clue-verify/references/readable-references.md":           "69ba3b4865a2a66951e2898bd5a91b80206cb3f107126bbdff20c99a8477762d",
		"clue-verify/references/repository-local-conventions.md":  "e3b6ce187f3dc352ba642acce5020a156662c14dee6f8f71ebaae98fe8a88972",
		"clue-verify/references/review-boundary.md":               "f9ea0c0c1724bb5322d8bffddb0f19878d95bfe0a7f247408e83837626f08f24",
		"clue-verify/references/verification-checklist.md":        "f07fa3ee6ad64716149923717eaba5fb9b398b8abf92a1e39db62fb0ec95bc70",
		"clue-verify/skill.md":                                    "9cbfcf0d7f2c9b52982ae2a118fff3d8e5daee4f3d8f15d6faf64519339f8d5e",
	}},
}

// Plan scans the target and returns the complete deterministic migration.
// It performs no writes.
func Plan(root string, opts Options) (MigrationPlan, error) {
	target, err := scaffold.PairVersion()
	if err != nil {
		return MigrationPlan{}, err
	}
	result := MigrationPlan{Target: target}
	checkAcceptancePolicy(root, &result)
	if opts.ReversalCost != "" && opts.ReversalCost != "low" && opts.ReversalCost != "high" {
		result.Findings = append(result.Findings, Finding{Migration: MigrationReversalCost, Message: "reversal-cost must be low or high"})
		return result, nil
	}
	if err := planCorpus(root, opts, &result); err != nil {
		return MigrationPlan{}, err
	}
	carriers, err := scaffold.ManagedCarrierFiles()
	if err != nil {
		return MigrationPlan{}, err
	}
	planCarriers(root, target, carriers, &result)
	planQualifiedReferences(root, &result)
	planClaudeEntryPoint(root, &result)
	planHubReleaseCheck(root, &result)
	planPromotedConstraints(root, &result)
	planLedgerBackfill(root, &result)
	planLedgerEvents(root, &result)
	planMilestoneLedgerBackfill(root, &result)
	planCriterionLedgerBackfill(root, &result)
	planEvidenceExport(root, &result)
	planHubRouteNames(root, &result)
	planCompetingWall(root, &result)
	planLegacyDecisionLog(root, &result)
	overviewFolders, err := planSystemOverviews(root, &result)
	if err != nil {
		return MigrationPlan{}, err
	}
	planRoleMarker(root, &result)
	planSpentAnalyses(root, &result)
	intentFolders, err := planProductIntent(root, &result)
	if err != nil {
		return MigrationPlan{}, err
	}
	// The corpus index is indexed once for every folder this whole plan
	// creates. Planning it per migration would put two changes on the same
	// path, and Apply preflights every change against the file as it stands
	// before it writes any of them: both would record the same Before, both
	// would pass, and the second write would then discard the rows the first
	// had just added. The loss would be silent, which is worse than a refusal.
	if err := planIndexRows(root, append(overviewFolders, intentFolders...), &result); err != nil {
		return MigrationPlan{}, err
	}
	planIndexHeaders(root, &result)
	planDeliveredHeaders(root, &result)
	sortPlan(&result)
	return result, nil
}

// checkAcceptancePolicy is a read-only precondition, not a policy migration.
func checkAcceptancePolicy(root string, result *MigrationPlan) {
	if linkedAncestor(root, acceptpolicy.Path) {
		result.Findings = append(result.Findings, Finding{Path: acceptpolicy.Path, Message: "acceptance policy is behind a symlink; resolve the repository-owned path before migration"})
		return
	}
	if _, _, err := acceptpolicy.Load(root); err != nil {
		result.Findings = append(result.Findings, Finding{Path: acceptpolicy.Path, Message: "acceptance policy cannot be resolved: " + err.Error()})
	}
}

// planLedgerEvents converts an existing version-one ledger without changing
// its effective identities and adds the built-in union merge driver required
// by the one-event-per-line representation.
func planLedgerEvents(root string, result *MigrationPlan) {
	ledgerWillExist := ledger.Exists(root)
	for _, change := range result.Changes {
		if change.Path == ledger.DefaultPath {
			ledgerWillExist = true
		}
	}
	if !ledgerWillExist {
		return
	}
	if ledger.Exists(root) {
		l, err := ledger.Load(root)
		if err != nil {
			// Silence here reads as health: without this the command reports
			// "no changes needed" for a repository whose ledger it could not
			// read, and any repair it would have offered disappears with it.
			result.Notices = append(result.Notices, Notice{
				Path:      ledger.DefaultPath,
				Migration: MigrationLedgerEvents,
				Message:   "could not be read, so no ledger migration was planned for it: " + err.Error(),
			})
		}
		if err == nil {
			before, readErr := os.ReadFile(filepath.Join(root, filepath.FromSlash(ledger.DefaultPath)))
			description := ""
			switch {
			case l.Version() == 1:
				l.ConvertV2()
				description = "convert the identity ledger to append-only events"
			case l.Damage() != "":
				// A ledger Git's union merge combined reads correctly but is
				// written twice over, and migration is the command an adopter
				// already runs to bring a repository up to date. Leaving it
				// out was why a damaged ledger had no repair at all.
				description = "repair the identity ledger combined by Git's union merge"
			}
			if readErr == nil && description != "" {
				after, bytesErr := l.Bytes()
				if bytesErr == nil {
					result.Changes = append(result.Changes, Change{Path: ledger.DefaultPath, Migration: MigrationLedgerEvents, Description: description, Existed: true, Before: before, After: after})
					// The rewritten ledger no longer carries allocation
					// settings, so a repository whose settings were still
					// inline has to receive them in their own file by the same
					// plan. Without this the migration silently returns a
					// coordinated team to local allocation, which is the
					// collision the coordination existed to prevent.
					planCoordinationSplit(root, l, result)
				}
			}
		}
	}
	attrPath := filepath.Join(root, ".gitattributes")
	before, err := os.ReadFile(attrPath)
	existed := err == nil
	if err != nil && !os.IsNotExist(err) {
		return
	}
	after, added := ledger.WithUnionAttribute(before)
	if !added {
		return
	}
	result.Changes = append(result.Changes, Change{Path: ".gitattributes", Migration: MigrationLedgerEvents, Description: "add the identity ledger union merge rule", Existed: existed, Before: before, After: after})
}

// planCoordinationSplit writes the allocation settings beside a ledger that is
// being rewritten, when the repository is coordinated and has no settings file
// yet. A local-mode repository needs none: the absence of the file is what
// local means.
func planCoordinationSplit(root string, l *ledger.Ledger, result *MigrationPlan) {
	coord := l.Coordination()
	if coord.Mode != "git" {
		return
	}
	path := filepath.Join(root, filepath.FromSlash(ledger.CoordinationPath))
	if _, err := os.Stat(path); err == nil {
		return
	}
	after, err := ledger.CoordinationBytes(coord)
	if err != nil {
		return
	}
	result.Changes = append(result.Changes, Change{
		Path:        ledger.CoordinationPath,
		Migration:   MigrationLedgerEvents,
		Description: "record identity coordination beside the ledger, where a merge cannot combine two teams' settings",
		Existed:     false,
		After:       after,
	})
}

// planRoleMarker reports an undeclared repository and writes nothing.
//
// Materializing the marker here would be a guess with a plausible-looking
// answer: migration cannot tell Cliewen's own repository from an adopter,
// which is the very ambiguity the marker exists to end. clue init writes it
// for a new repository; an established one declares its role in a reviewed
// change.
func planRoleMarker(root string, result *MigrationPlan) {
	if role.Exists(root) {
		return
	}
	result.Notices = append(result.Notices, Notice{
		Path:      role.DefaultPath,
		Migration: MigrationRoleMarker,
		Message:   "repository has not declared its Cliewen role; add " + role.DefaultPath + " with role: adopter, or role: source in Cliewen's own repository",
	})
}

// planSpentAnalyses reports each analysis that has done its work.
//
// The report is deliberately inert. Whether a spike is genuinely finished
// rests on a human's declaration that its findings reached a durable
// artifact, and acting on that declaration is a deletion — which ADR-034
// keeps inside a reviewed change with Git history as the archive.
func planSpentAnalyses(root string, result *MigrationPlan) {
	c, issues := scanForPlanning(root)
	if len(issues) > 0 {
		return // parse-level problems are corpus.Validate's judgment, not migration's
	}
	for _, spent := range corpus.SpentAnalyses(c) {
		result.Notices = append(result.Notices, Notice{
			Path:      spent.Path,
			Migration: MigrationSpentAnalysis,
			Message: "findings are carried by " + strings.Join(spent.CarriedBy, ", ") +
				" and " + strings.Join(spent.Plans, ", ") + " is complete; retire it in a reviewed change if it has nothing left to say",
		})
	}
}

// planProductIntent materializes the optional use-case folder and reports a
// missing vision without writing one.
//
// The asymmetry is the whole decision. A repository proves what its system
// does and cannot prove why anyone wanted it, so a migration that drafted a
// vision would be inventing the one artifact in the corpus with no evidence
// base — and, because an unreplaced bootstrap fails validation, it would turn
// a green adopter corpus red in the run that was meant to move it forward. The
// use-case folder asserts nothing, so it is written like any other structure.
//
// The report is a notice rather than a finding: a corpus that has never stated
// a direction is valid, and blocking a migration on it would strand every
// repository onboarded before the artifact existed (ADR-067).
func planProductIntent(root string, result *MigrationPlan) ([]createdFolder, error) {
	files, err := scaffold.UseCaseFolderBootstrapFiles()
	if err != nil {
		return nil, err
	}
	var created []createdFolder
	for rel, content := range files {
		if hasLinkBoundary(root, rel) {
			result.Findings = append(result.Findings, Finding{Path: rel, Migration: MigrationProductIntent, Message: "optional use-case folder is behind a symlink; resolve the repository-owned path before migration"})
			continue
		}
		if _, readErr := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); os.IsNotExist(readErr) {
			result.Changes = append(result.Changes, Change{Path: rel, Migration: MigrationProductIntent, Description: "add the optional use-case folder; it may stay empty, and nothing measures its absence", After: content})
			created = append(created, createdFolder{Readme: rel, Migration: MigrationProductIntent})
		} else if readErr != nil {
			return nil, readErr
		}
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(corpus.VisionPath))); os.IsNotExist(err) {
		result.Notices = append(result.Notices, Notice{
			Path:      corpus.VisionPath,
			Migration: MigrationProductIntent,
			Message:   "this corpus states no vision, and that is valid; migration cannot write one because nothing in a repository proves why a product exists — elicit or infer it in a reviewed change, or leave it absent deliberately",
		})
	} else if err != nil {
		return nil, err
	}
	return created, nil
}

func planSystemOverviews(root string, result *MigrationPlan) ([]createdFolder, error) {
	files, err := scaffold.OverviewBootstrapFiles()
	if err != nil {
		return nil, err
	}
	var created []createdFolder
	for rel, content := range files {
		if hasLinkBoundary(root, rel) {
			result.Findings = append(result.Findings, Finding{Path: rel, Migration: MigrationSystemOverviews, Message: "canonical system overview is behind a symlink; resolve the repository-owned path before migration"})
			continue
		}
		full := filepath.Join(root, filepath.FromSlash(rel))
		existing, readErr := os.ReadFile(full)
		switch {
		case os.IsNotExist(readErr):
			result.Changes = append(result.Changes, Change{Path: rel, Migration: MigrationSystemOverviews, Description: "create the canonical system overview bootstrap; draft repository-specific truth before validation", After: content})
			created = append(created, createdFolder{Readme: rel, Migration: MigrationSystemOverviews})
		case readErr != nil:
			return nil, readErr
		case bytes.Contains(existing, []byte(scaffold.OverviewBootstrapMarker)):
			result.Notices = append(result.Notices, Notice{Path: rel, Migration: MigrationSystemOverviews, Message: "canonical system overview is still a bootstrap; draft repository-specific truth before validation"})
		}
	}
	return created, nil
}

// createdFolder is one docs/ folder a migration's plan brings into existence,
// with the migration that owns it. The pair is what lets one index-row change
// carry folders from more than one migration without misattributing them.
type createdFolder struct {
	Readme    string // repository-relative path of the folder's README
	Migration string
}

// ownersInRegistryOrder returns the distinct migrations owning folders, in the
// registry's own order. That order is stable and is the order a reader
// following the plan from top to bottom meets those migrations in.
//
// An owner the registry does not list still appears, after the ones it does.
// Callers index the first element to attribute a change, so dropping such an
// owner would turn a mis-registered migration into a panic on a plan that is
// otherwise correct — a worse failure than reporting the ID as it stands.
func ownersInRegistryOrder(folders []createdFolder) []string {
	var owners []string
	seen := map[string]bool{}
	for _, definition := range orderedMigrations {
		for _, folder := range folders {
			if folder.Migration == definition.ID {
				owners = append(owners, definition.ID)
				seen[definition.ID] = true
				break
			}
		}
	}
	for _, folder := range folders {
		if !seen[folder.Migration] {
			owners = append(owners, folder.Migration)
			seen[folder.Migration] = true
		}
	}
	return owners
}

// indexRowDescription describes the one index change in terms of who caused it.
//
// A single contributing migration is already named by the change's own
// Migration field, so the description stays exactly as it reads when that
// migration is the only docs writer in the plan. More than one is the case the
// field cannot express: the change carries every contributor's rows but can be
// attributed to only one of them, so the folders are grouped under the
// migration that created each. Without this, a reader is told that the
// migration named on the line indexed folders another migration created.
func indexRowDescription(indexed []createdFolder, owners []string) string {
	const base = "index the folders this migration plan creates"
	if len(owners) < 2 {
		return base
	}
	groups := make([]string, 0, len(owners))
	for _, owner := range owners {
		var names []string
		for _, folder := range indexed {
			if folder.Migration == owner {
				names = append(names, path.Base(path.Dir(folder.Readme))+"/")
			}
		}
		groups = append(groups, strings.Join(names, ", ")+" ("+owner+")")
	}
	return base + ": " + strings.Join(groups, "; ")
}

// planIndexRows keeps the corpus index truthful about the folders this plan
// creates. Most migrations write outside docs/ entirely; the ones that do not
// would otherwise leave a created folder unreferenced, which validate reports
// as drift the operator never caused.
//
// Only rows for folders this plan creates are added — pre-existing index drift
// belongs to clue scaffold, not to a migration. And there is exactly one
// change for docs/README.md however many migrations contributed to it: Apply
// preflights every change against the file as it stands before it writes any
// of them, so two changes on one path would both record the same Before, both
// pass, and the second write would discard the rows the first had just added.
//
// That single change can be attributed to only one migration, so when several
// contributed the description names the folders each of them created. The
// alternative — crediting the first contributor alone — tells the operator
// that one migration indexed folders another one made.
func planIndexRows(root string, created []createdFolder, result *MigrationPlan) error {
	if len(created) == 0 {
		return nil
	}
	sort.Slice(created, func(i, j int) bool { return created[i].Readme < created[j].Readme })
	// A blocked index blocks every folder in the plan, including the ones whose
	// rows this function never reaches, so the report is attributed to the
	// first contributor rather than to the narrower set that produced rows.
	blocked := ownersInRegistryOrder(created)[0]
	const rel = "docs/README.md"
	if hasLinkBoundary(root, rel) {
		result.Findings = append(result.Findings, Finding{Path: rel, Migration: blocked, Message: "corpus index is behind a symlink; resolve the repository-owned path before migration"})
		return nil
	}
	before, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if os.IsNotExist(err) {
		return nil // no corpus index to keep truthful; validate reports the missing README
	}
	if err != nil {
		return err
	}
	text := string(before)
	start := strings.Index(text, scaffold.IndexStart)
	end := strings.Index(text, scaffold.IndexEnd)
	if start < 0 || end < 0 || end < start {
		result.Notices = append(result.Notices, Notice{Path: rel, Migration: blocked, Message: "corpus index block is missing or malformed, so the folders this migration plan creates were not indexed; repair the markers and run clue scaffold"})
		return nil
	}
	eol := "\n"
	if strings.Contains(text, "\r\n") {
		eol = "\r\n"
	}
	block := text[start+len(scaffold.IndexStart) : end]
	var rows string
	// Only the folders that actually produce a row are credited. A folder the
	// index already covers contributed nothing to this change, so naming its
	// migration would attribute an edit to a migration that made none.
	var indexed []createdFolder
	for _, folder := range created {
		name := path.Base(path.Dir(folder.Readme)) // architecture, design, use-cases
		target := name + "/README.md"
		if strings.Contains(block, "("+target+")") || strings.Contains(block, "("+name+"/") ||
			strings.Contains(rows, "("+target+")") {
			continue
		}
		// The same row shape scaffold appends for a subfolder, so a later
		// regeneration recognizes this line as covering the entry and leaves
		// any description the author adds to it alone.
		rows += "- [" + name + "/](" + target + ")" + eol
		indexed = append(indexed, folder)
	}
	if rows == "" {
		return nil
	}
	owners := ownersInRegistryOrder(indexed)
	if !strings.HasSuffix(block, eol) {
		rows = eol + rows
	}
	after := text[:end] + rows + text[end:]
	result.Changes = append(result.Changes, Change{
		Path:        rel,
		Migration:   owners[0],
		Description: indexRowDescription(indexed, owners),
		Existed:     true,
		Before:      before,
		After:       []byte(after),
	})
	return nil
}

// Apply writes a complete, previously planned migration. It rechecks every
// source byte immediately before writing so a changed target cannot be
// overwritten after preview. Any preflight finding is a hard stop.
func Apply(root string, plan MigrationPlan) error {
	if len(plan.Findings) > 0 {
		return errors.New("migration has unresolved findings; no files were changed")
	}
	for _, change := range plan.Changes {
		full := filepath.Join(root, filepath.FromSlash(change.Path))
		if hasLinkBoundary(root, change.Path) {
			return fmt.Errorf("%s: path is symlinked; no files were changed", change.Path)
		}
		got, err := os.ReadFile(full)
		if !change.Existed && os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return fmt.Errorf("%s: read before apply: %w; no files were changed", change.Path, err)
		}
		if !change.Existed {
			return fmt.Errorf("%s: appeared after planning; rerun preview; no files were changed", change.Path)
		}
		if !bytes.Equal(got, change.Before) {
			return fmt.Errorf("%s: changed after planning; rerun preview; no files were changed", change.Path)
		}
	}
	var applied []appliedFile
	for _, change := range plan.Changes {
		path := filepath.Join(root, filepath.FromSlash(change.Path))
		entry, err := applyFile(path, change.After, change.Existed)
		if err != nil {
			rollbackErrors := rollback(applied)
			if len(rollbackErrors) > 0 {
				return fmt.Errorf("%s: apply failed: %w; rollback also failed: %s", change.Path, err, strings.Join(rollbackErrors, "; "))
			}
			return fmt.Errorf("%s: apply failed: %w; earlier writes were rolled back", change.Path, err)
		}
		applied = append(applied, entry)
	}
	for _, entry := range applied {
		if entry.backup != "" {
			_ = os.Remove(entry.backup)
		}
	}
	return nil
}

func planCorpus(root string, opts Options, result *MigrationPlan) error {
	docs := filepath.Join(root, "docs")
	info, err := os.Stat(docs)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("no docs tree under %q — migration applies to an existing Cliewen corpus", root)
	}
	return filepath.WalkDir(docs, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			return nil
		}
		rel, err := filepath.Rel(root, filePath)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if hasLinkBoundary(root, rel) {
			// Classify before reporting, so a prose README behind a link does
			// not block the plan. An unreadable one is exactly what the
			// finding is for, so a failed read reports rather than skips.
			data, readErr := os.ReadFile(filePath)
			if readErr != nil || isArtifactFile(entry.Name(), data) {
				result.Findings = append(result.Findings, Finding{Path: rel, Migration: MigrationStatusLifecycle, Message: "corpus artifact is behind a symlink; resolve the repository-owned path before migrating"})
			}
			return nil
		}
		before, err := os.ReadFile(filePath)
		if err != nil {
			return err
		}
		if !isArtifactFile(entry.Name(), before) {
			return nil
		}
		after, changes, findings := migrateArtifact(rel, before, opts.ReversalCost)
		result.Findings = append(result.Findings, findings...)
		if !bytes.Equal(before, after) {
			result.Changes = append(result.Changes, Change{Path: rel, Migration: migrationForArtifact(changes), Description: strings.Join(changes, "; "), Existed: true, Before: before, After: after})
		}
		return nil
	})
}

// isArtifactFile reports whether a walked docs file participates in the
// migration. Only READMEs need the test: a folder README is prose, but a
// capability's README carries frontmatter and is as much an artifact as any
// other file the validator judges. corpus.Scan draws the line at a complete
// frontmatter block — an unclosed one counts as prose there — so drawing it
// the same way here keeps the migration from reporting a file that
// clue validate accepts, and from silently skipping one it rejects.
func isArtifactFile(name string, data []byte) bool {
	if name != "README.md" {
		return true
	}
	_, inner, ok, err := splitFrontmatter(string(data))
	if !ok || err != nil {
		return false
	}
	// A folder README's type: index header has no identity, and corpus.Scan
	// does not treat it as an artifact either (PDR-065).
	var fields map[string]any
	if yaml.Unmarshal([]byte(inner), &fields) != nil {
		return true // let artifact migration report the broken block
	}
	_, hasID := fields["id"]
	return hasID
}

func migrateArtifact(rel string, before []byte, reversalCost string) ([]byte, []string, []Finding) {
	text := string(before)
	end, fields, ok, err := readFrontmatter(text)
	if err != nil {
		return before, nil, []Finding{{Path: rel, Migration: MigrationReversalCost, Message: "frontmatter is ambiguous; resolve it before migration: " + err.Error()}}
	}
	if !ok {
		return before, nil, nil
	}
	var changes []string
	var findings []Finding
	front := text[:end]
	if fields.Type == "decision" && fields.HasReversalCost {
		findings = append(findings, Finding{Path: rel, Migration: MigrationReversalCost, Message: "decisions route cost by record type and must not carry reversal-cost; resolve it by hand before resuming"})
	} else if fields.HasReversalCost && fields.ReversalCost != "low" && fields.ReversalCost != "high" {
		findings = append(findings, Finding{Path: rel, Migration: MigrationReversalCost, Message: "reversal-cost is not low or high; resolve its semantic classification by hand before resuming"})
	}
	if fields.Type == "decision" && fields.HasProvenance {
		findings = append(findings, Finding{Path: rel, Migration: MigrationReversalCost, Message: "decisions carry provenance in status, not in a provenance field; resolve it by hand before resuming"})
	}
	if fields.Type != "decision" && fields.HasProvenance && fields.Provenance != "inferred" && fields.Provenance != "verified" {
		findings = append(findings, Finding{Path: rel, Migration: MigrationReversalCost, Message: "provenance is not inferred or verified; resolve it by hand before resuming"})
	}
	if fields.Type != "decision" && fields.HasReversalCost && !fields.HasProvenance {
		findings = append(findings, Finding{Path: rel, Migration: MigrationReversalCost, Message: "reversal-cost requires a provenance field; resolve it by hand before resuming"})
	}
	if fields.Provenance == "inferred" && fields.Type != "decision" && !fields.HasReversalCost {
		if reversalCost == "" {
			findings = append(findings, Finding{Path: rel, Migration: MigrationReversalCost, Message: "inferred meaning has no reversal-cost; choose --reversal-cost=low or --reversal-cost=high"})
		} else if !fields.ProvenanceSimple {
			findings = append(findings, Finding{Path: rel, Migration: MigrationReversalCost, Message: "provenance syntax is not a plain scalar; add reversal-cost by hand before resuming"})
		} else {
			updated, inserted := insertAfterField(front, "provenance", "reversal-cost: "+reversalCost)
			if !inserted {
				findings = append(findings, Finding{Path: rel, Migration: MigrationReversalCost, Message: "provenance field is not a safe top-level line; add reversal-cost by hand before resuming"})
			} else {
				front = updated
				changes = append(changes, "add reversal-cost: "+reversalCost)
			}
		}
	}
	if fields.Provenance == "verified" && fields.Type != "decision" && fields.HasReversalCost {
		updated, removed := removeField(front, "reversal-cost")
		if !removed {
			findings = append(findings, Finding{Path: rel, Migration: MigrationReversalCost, Message: "reversal-cost is not a safe top-level field; remove it by hand after verification before resuming"})
		} else {
			front = updated
			changes = append(changes, "remove reversal-cost after verification")
		}
	}
	if fields.Status == "verified" && fields.Type != "decision" {
		if fields.Type == "architecture" || fields.Type == "analysis" {
			if !fields.StatusSimple {
				findings = append(findings, Finding{Path: rel, Migration: MigrationStatusLifecycle, Message: "status syntax is not a safe top-level line; change verified to active by hand before resuming"})
			} else {
				updated, replaced := replaceField(front, "status", "active")
				if !replaced {
					findings = append(findings, Finding{Path: rel, Migration: MigrationStatusLifecycle, Message: "status syntax is not a safe top-level line; change verified to active by hand before resuming"})
				} else {
					front = updated
					changes = append(changes, "status verified -> active")
				}
			}
		} else {
			findings = append(findings, Finding{Path: rel, Migration: MigrationStatusLifecycle, Message: "status verified on a non-architecture/non-analysis type is semantic; choose its current lifecycle by hand"})
		}
	}
	if fields.Status == "retired" && fields.Type != "goal" && fields.Type != "plan" && fields.Type != "decision" && fields.Type != "change" && fields.Type != "tasks" && fields.Type != "open-questions" {
		findings = append(findings, Finding{Path: rel, Migration: MigrationStatusLifecycle, Message: "retired is no longer a resting status; delete or supersede this artifact by hand before resuming"})
	}
	if len(findings) > 0 {
		return before, nil, findings
	}
	if len(changes) == 0 {
		return before, nil, nil
	}
	return []byte(front + text[end:]), changes, nil
}

type artifactFields struct {
	Type             string
	Status           string
	StatusSimple     bool
	Provenance       string
	ProvenanceSimple bool
	HasProvenance    bool
	ReversalCost     string
	HasReversalCost  bool
}

// openingFence reports the byte length of the leading `---` line, accepting
// either line ending so a CRLF artifact is read as-is rather than normalized.
func openingFence(text string) (int, bool) {
	switch {
	case strings.HasPrefix(text, "---\r\n"):
		return len("---\r\n"), true
	case strings.HasPrefix(text, "---\n"):
		return len("---\n"), true
	}
	return 0, false
}

// splitFrontmatter locates the frontmatter block by scanning lines in the
// original text. It never rewrites line endings: every terminator the file
// already had — including a mixed set — is left exactly where it was, and
// edits below reuse the terminator of the line they touch.
func splitFrontmatter(text string) (int, string, bool, error) {
	openLength, ok := openingFence(text)
	if !ok {
		return 0, "", false, nil
	}
	for pos := openLength; pos <= len(text); {
		line, next := text[pos:], len(text)
		if lineEnd := strings.IndexByte(line, '\n'); lineEnd >= 0 {
			line, next = line[:lineEnd], pos+lineEnd+1
		}
		if strings.TrimSuffix(line, "\r") == "---" {
			return next, text[openLength:pos], true, nil
		}
		if next == pos {
			break
		}
		pos = next
	}
	return 0, "", false, errors.New("frontmatter closing fence is missing")
}

func readFrontmatter(text string) (int, artifactFields, bool, error) {
	end, inner, ok, err := splitFrontmatter(text)
	if err != nil || !ok {
		return 0, artifactFields{}, false, err
	}
	front := text[:end]
	var raw map[string]any
	if err := yaml.Unmarshal([]byte(inner), &raw); err != nil {
		return 0, artifactFields{}, false, err
	}
	field := func(name string) (string, bool) {
		value, exists := raw[name]
		if !exists {
			return "", false
		}
		str, ok := value.(string)
		return str, ok
	}
	typ, _ := field("type")
	status, statusOK := field("status")
	provenance, provenanceOK := field("provenance")
	reversalCost, _ := field("reversal-cost")
	_, hasProvenance := raw["provenance"]
	_, hasCostField := raw["reversal-cost"]
	return end, artifactFields{Type: typ, Status: status, StatusSimple: statusOK && isSimpleScalar(front, "status", status), Provenance: provenance, ProvenanceSimple: provenanceOK && isSimpleScalar(front, "provenance", provenance), HasProvenance: hasProvenance, ReversalCost: reversalCost, HasReversalCost: hasCostField}, true, nil
}

// topLevelField returns the submatch indexes of the one unindented line
// declaring key. An indented match belongs to a nested mapping or to block
// scalar content, and editing it would silently rewrite something other than
// the field being migrated; several top-level matches are equally ambiguous.
// Both cases return false so the caller raises a finding instead of writing.
func topLevelField(front, key string) ([]int, bool) {
	var found [][]int
	for _, match := range fieldLineRe.FindAllStringSubmatchIndex(front, -1) {
		if match[3] != match[2] {
			continue
		}
		if front[match[4]:match[5]] != key {
			continue
		}
		found = append(found, match)
	}
	if len(found) != 1 {
		return nil, false
	}
	return found[0], true
}

// trailingComment returns the ` # …` remainder of a field value, which a
// replacement must carry over. A `#` not preceded by whitespace is part of
// the scalar, not a comment.
func trailingComment(rawValue string) string {
	hash := strings.Index(rawValue, "#")
	if hash <= 0 || (rawValue[hash-1] != ' ' && rawValue[hash-1] != '\t') {
		return ""
	}
	return " " + rawValue[hash:]
}

func isSimpleScalar(front, key, value string) bool {
	match, ok := topLevelField(front, key)
	if !ok {
		return false
	}
	raw := strings.TrimSpace(front[match[8]:match[9]])
	if raw == value {
		return true
	}
	if comment := trailingComment(raw); comment != "" {
		return strings.TrimSpace(strings.TrimSuffix(raw, strings.TrimPrefix(comment, " "))) == value
	}
	return false
}

func insertAfterField(front, key, line string) (string, bool) {
	match, ok := topLevelField(front, key)
	if !ok {
		return front, false
	}
	// Reuse the anchor line's own terminator so an inserted line matches the
	// file it lands in instead of imposing one ending on the whole artifact.
	eol := front[match[10]:match[11]]
	if eol == "" {
		return front, false
	}
	end := match[1]
	return front[:end] + line + eol + front[end:], true
}

func replaceField(front, key, value string) (string, bool) {
	match, ok := topLevelField(front, key)
	if !ok {
		return front, false
	}
	lineStart, lineEnd := match[0], match[1]
	prefix := front[lineStart:match[8]]
	suffix := trailingComment(front[match[8]:match[9]])
	eol := front[match[10]:match[11]]
	return front[:lineStart] + prefix + value + suffix + eol + front[lineEnd:], true
}

func removeField(front, key string) (string, bool) {
	match, ok := topLevelField(front, key)
	if !ok {
		return front, false
	}
	return front[:match[0]] + front[match[1]:], true
}

func migrationForArtifact(changes []string) string {
	for _, change := range changes {
		if strings.HasPrefix(change, "status ") {
			return MigrationStatusLifecycle
		}
	}
	return MigrationReversalCost
}

func planCarriers(root, target string, expected map[string][]byte, result *MigrationPlan) {
	for rel, want := range expected {
		if strings.HasPrefix(rel, ".github/workflows/") {
			planCaller(root, rel, want, target, result)
			continue
		}
		planManagedFile(root, rel, want, target, result)
	}
}

// planManagedFile takes target because a preview must name the release whose
// bytes it is about to write. Both descriptions below used to name the release
// the carrier was *recognized* as, which is the one fact about the write that
// is certainly not true of it: the bytes are always the target's. An adopter
// upgrading from 0.11.2 read "with release 0.11.2 content" and had every reason
// to think the migration was rewriting them backwards.
func planManagedFile(root, rel string, want []byte, target string, result *MigrationPlan) {
	if hasLinkBoundary(root, rel) {
		result.Notices = append(result.Notices, Notice{Path: rel, Migration: MigrationManagedCarriers, Message: "managed carrier is behind a symlink; migration does not write through that boundary"})
		return
	}
	full := filepath.Join(root, filepath.FromSlash(rel))
	got, err := os.ReadFile(full)
	if os.IsNotExist(err) {
		if strings.HasPrefix(rel, ".claude/") {
			result.Notices = append(result.Notices, Notice{Path: rel, Migration: MigrationManagedCarriers, Message: "managed mirror is not present; init or its symlink boundary owns materialization"})
			return
		}
		legacyRel := strings.TrimPrefix(rel, ".agents/skills/")
		if legacyRel != rel {
			if oldVersion := skillVersion(root, legacyRel); oldVersion != "" && releaseDigest(oldVersion, legacyRel) == "" {
				// A new file inside an established skill has its own sibling
				// manifest to identify the release that did not publish it.
				result.Changes = append(result.Changes, Change{Path: rel, Migration: MigrationManagedCarriers, Description: fmt.Sprintf("add generated carrier with release %s content; the skill is recognized as release %s, which did not publish this file", target, oldVersion), After: want})
				return
			}
			if oldVersion := recognizedManagedSkillRelease(root, legacyRel); oldVersion != "" {
				// A new whole skill has no sibling of its own to identify the
				// installed release. The complete remaining managed set does:
				// only an exact published set may authorize an addition. The
				// target release owns the new bytes; the recognized release
				// explains why it is safe to introduce them.
				result.Changes = append(result.Changes, Change{Path: rel, Migration: MigrationManagedCarriers, Description: fmt.Sprintf("add generated carrier with release %s content; the remaining managed skill set is recognized as release %s, which did not publish this file", target, oldVersion), After: want})
				return
			}
		}
		result.Findings = append(result.Findings, Finding{Path: rel, Migration: MigrationManagedCarriers, Message: "managed carrier is missing; run clue init or restore it before migrating"})
		return
	}
	if err != nil {
		result.Findings = append(result.Findings, Finding{Path: rel, Migration: MigrationManagedCarriers, Message: "managed carrier cannot be read: " + err.Error()})
		return
	}
	if bytes.Equal(got, want) {
		return
	}
	legacyRel := legacyCarrierRel(rel)
	if oldVersion := legacyVersion(legacyRel, got); oldVersion != "" {
		result.Changes = append(result.Changes, Change{Path: rel, Migration: MigrationManagedCarriers, Description: fmt.Sprintf("replace generated carrier %s, recognized as release %s, with release %s content", legacyRel, oldVersion, target), Existed: true, Before: got, After: want})
		return
	}
	result.Findings = append(result.Findings, Finding{Path: rel, Migration: MigrationManagedCarriers, Message: "managed carrier differs from every supported generated release; local edits are never overwritten"})
}

// recognizedManagedSkillRelease returns the release proved by every carrier
// that release shipped, while rel itself is absent from that release. It is
// deliberately stricter than recognizing one sibling: a partial or locally
// edited skill set must remain a finding, not become authority to introduce a
// new managed directory.
func recognizedManagedSkillRelease(root, rel string) string {
	for _, release := range legacyDigests {
		if releaseDigest(release.Version, rel) != "" {
			continue
		}
		recognized := len(release.Files) > 0
		for knownRel, want := range release.Files {
			data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(".agents/skills/"+knownRel)))
			if err != nil {
				recognized = false
				break
			}
			digest := sha256.Sum256(data)
			if hex.EncodeToString(digest[:]) != want {
				recognized = false
				break
			}
		}
		if recognized {
			return release.Version
		}
	}
	return ""
}

func legacyCarrierRel(rel string) string {
	legacyRel := strings.TrimPrefix(rel, ".agents/skills/")
	legacyRel = strings.TrimPrefix(legacyRel, ".claude/skills/")
	if strings.HasSuffix(legacyRel, "/SKILL.md") {
		legacyRel = strings.TrimSuffix(legacyRel, "/SKILL.md") + "/skill.md"
	}
	return legacyRel
}

func planCaller(root, rel string, want []byte, target string, result *MigrationPlan) {
	if hasLinkBoundary(root, rel) {
		result.Findings = append(result.Findings, Finding{Path: rel, Migration: MigrationManagedCarriers, Message: "thin CI caller is behind a symlink; resolve the repository-owned path before migrating"})
		return
	}
	full := filepath.Join(root, filepath.FromSlash(rel))
	got, err := os.ReadFile(full)
	if os.IsNotExist(err) {
		// ADR-060: a repository adopted before the caller shipped has no
		// caller because the template did not exist yet, not because it
		// declined one. The bytes are the target's own, and the adopter-owned
		// choices this write leaves at their defaults are the same ones an
		// update already preserves, so creation takes no authority an update
		// did not already hold.
		result.Changes = append(result.Changes, Change{Path: rel, Migration: MigrationManagedCarriers, Description: fmt.Sprintf("create the thin CI caller with release %s content at the template's default runner, clue-source, and install-directory choices", target), After: want})
		return
	}
	if err != nil {
		result.Findings = append(result.Findings, Finding{Path: rel, Migration: MigrationManagedCarriers, Message: "thin CI caller cannot be read: " + err.Error()})
		return
	}
	updated, description, ok, message := updateCaller(got, want, target)
	if !ok {
		result.Findings = append(result.Findings, Finding{Path: rel, Migration: MigrationManagedCarriers, Message: message})
		return
	}
	if !bytes.Equal(got, updated) {
		result.Changes = append(result.Changes, Change{Path: rel, Migration: MigrationManagedCarriers, Description: description, Existed: true, Before: got, After: updated})
	}
}

func updateCaller(got, want []byte, target string) ([]byte, string, bool, string) {
	text := string(got)
	if regexp.MustCompile(`(?m)^\s*steps:`).MatchString(text) {
		return got, "", false, "caller contains steps; copied validation logic is semantic and must be replaced by hand"
	}
	uses := callerUsesRe.FindAllStringSubmatchIndex(text, -1)
	versions := callerVersionRe.FindAllStringSubmatchIndex(text, -1)
	if len(uses) != 1 || len(versions) != 1 {
		return got, "", false, "caller must contain exactly one upstream uses line and one clue-version line"
	}
	wantText := string(want)
	wantUses := callerUsesRe.FindStringSubmatch(wantText)
	wantVersion := callerVersionRe.FindStringSubmatch(wantText)
	if len(wantUses) == 0 || len(wantVersion) == 0 {
		return got, "", false, "embedded thin caller template is missing its upstream reference or version"
	}
	// The target argument is carried separately so callers cannot accidentally
	// update to an arbitrary value if a future template changes shape.
	if target == "" || wantVersion[3] != target {
		return got, "", false, "embedded carrier target version is inconsistent"
	}
	updated := text
	updated = replaceMatch(updated, uses[0], wantUses[4], 8, 9)
	// The first replacement changes indexes, so locate the version again.
	versions = callerVersionRe.FindAllStringSubmatchIndex(updated, -1)
	updated = replaceMatch(updated, versions[0], wantVersion[3], 6, 7)
	description := fmt.Sprintf("update upstream validation reference and clue-version to %s", target)
	return []byte(updated), description, true, ""
}

func replaceMatch(text string, match []int, value string, start, end int) string {
	return text[:match[start]] + value + text[match[end]:]
}

// releaseDigest returns the digest a named release published for rel, or ""
// when that release did not ship the file.
func releaseDigest(version, rel string) string {
	for _, release := range legacyDigests {
		if release.Version == version {
			return release.Files[rel]
		}
	}
	return ""
}

func skillVersion(root, rel string) string {
	skillDir := path.Dir(rel)
	if path.Base(skillDir) == "mappings" {
		skillDir = path.Dir(skillDir)
	}
	skillRel := path.Join(skillDir, "skill.md")
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(".agents/skills/"+skillRel)))
	if err != nil {
		return ""
	}
	return legacyVersion(skillRel, data)
}

// legacyVersion names the earliest release that published these exact bytes
// for rel, or "" when no supported release did. Identical bytes can span
// several releases; the manifest's own order decides, so the answer does not
// depend on how release strings compare.
func legacyVersion(rel string, data []byte) string {
	digest := sha256.Sum256(data)
	hexDigest := hex.EncodeToString(digest[:])
	for _, release := range legacyDigests {
		if release.Files[rel] == hexDigest {
			return release.Version
		}
	}
	return ""
}

func linkedAncestor(root, rel string) bool {
	dir := path.Dir(rel)
	prefix := ""
	for _, segment := range strings.Split(dir, "/") {
		prefix = path.Join(prefix, segment)
		info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(prefix)))
		if err != nil {
			if os.IsNotExist(err) {
				return false
			}
			return false
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return true
		}
	}
	return false
}

func hasLinkBoundary(root, rel string) bool {
	if linkedAncestor(root, rel) {
		return true
	}
	info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel)))
	return err == nil && info.Mode()&fs.ModeSymlink != 0
}

type appliedFile struct {
	path    string
	backup  string
	created bool
}

func applyFile(path string, data []byte, existed bool) (appliedFile, error) {
	entry := appliedFile{path: path}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		if !existed {
			return entry, errors.New("file appeared after preflight")
		}
		mode = info.Mode().Perm()
	} else if existed {
		return entry, err
	} else if !os.IsNotExist(err) {
		return entry, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return entry, err
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".clue-migrate-*")
	if err != nil {
		return entry, err
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		return entry, err
	}
	if err := temp.Chmod(mode); err != nil {
		_ = temp.Close()
		return entry, err
	}
	if err := temp.Close(); err != nil {
		return entry, err
	}
	if !existed {
		if err := os.Rename(tempName, path); err != nil {
			return entry, err
		}
		entry.created = true
		return entry, nil
	}
	backup, err := os.CreateTemp(filepath.Dir(path), ".clue-migrate-backup-*")
	if err != nil {
		return entry, err
	}
	backupName := backup.Name()
	if err := backup.Close(); err != nil {
		_ = os.Remove(backupName)
		return entry, err
	}
	if err := os.Remove(backupName); err != nil {
		return entry, err
	}
	if err := os.Rename(path, backupName); err != nil {
		return entry, err
	}
	if err := os.Rename(tempName, path); err != nil {
		_ = os.Rename(backupName, path)
		return entry, err
	}
	entry.backup = backupName
	return entry, nil
}

func rollback(applied []appliedFile) []string {
	var failures []string
	for i := len(applied) - 1; i >= 0; i-- {
		entry := applied[i]
		if entry.created {
			if err := os.Remove(entry.path); err != nil && !os.IsNotExist(err) {
				failures = append(failures, entry.path+": "+err.Error())
			}
			continue
		}
		if entry.backup == "" {
			continue
		}
		if err := os.Remove(entry.path); err != nil && !os.IsNotExist(err) {
			failures = append(failures, entry.path+": "+err.Error())
			continue
		}
		if err := os.Rename(entry.backup, entry.path); err != nil {
			failures = append(failures, entry.path+": "+err.Error())
		}
	}
	return failures
}

func sortPlan(plan *MigrationPlan) {
	sort.Slice(plan.Changes, func(i, j int) bool { return plan.Changes[i].Path < plan.Changes[j].Path })
	sort.Slice(plan.Findings, func(i, j int) bool {
		if plan.Findings[i].Path != plan.Findings[j].Path {
			return plan.Findings[i].Path < plan.Findings[j].Path
		}
		if plan.Findings[i].Migration != plan.Findings[j].Migration {
			return plan.Findings[i].Migration < plan.Findings[j].Migration
		}
		return plan.Findings[i].Message < plan.Findings[j].Message
	})
	// Notices tiebreak like findings do. Path alone leaves two notices about
	// the same file in whatever order planning happened to append them, and
	// sort.Slice is not stable — a preview that reordered itself between runs
	// would look like the target changed when nothing did.
	sort.Slice(plan.Notices, func(i, j int) bool {
		if plan.Notices[i].Path != plan.Notices[j].Path {
			return plan.Notices[i].Path < plan.Notices[j].Path
		}
		if plan.Notices[i].Migration != plan.Notices[j].Migration {
			return plan.Notices[i].Migration < plan.Notices[j].Migration
		}
		return plan.Notices[i].Message < plan.Notices[j].Message
	})
}

// planQualifiedReferences reports every external reference that names no
// repository, in the same shape the registry uses for semantic cases.
//
// This migration is deliberately report-only. A bare forge number cannot be
// qualified mechanically: the file does not say which repository was meant,
// and the one reference already known to be wrong in a Cliewen corpus resolved
// perfectly in the wrong namespace. Guessing the adopter's own slug would
// cement exactly that mistake behind a form no later check can question. The
// adopter resolves each one in a reviewed change.
func planQualifiedReferences(root string, result *MigrationPlan) {
	// Scan's second return is the parse-level issue list, not a fatal: an
	// adopter's pre-upgrade corpus is exactly where a stray file without
	// frontmatter is likely, and treating that as a reason to report nothing
	// would silence the migration for the population it exists to serve. The
	// artifacts it did parse are still every artifact it could read.
	scanned, _ := corpus.Scan(root)
	if scanned == nil {
		return
	}
	for _, issue := range corpus.BareReferenceIssues(scanned) {
		result.Findings = append(result.Findings, Finding{
			Path:      issue.Path,
			Migration: MigrationQualifiedReferences,
			Message:   issue.Msg + "; this cannot be repaired mechanically, because nothing here says which repository was meant",
		})
	}
}

// entryPointLocation is a place Claude Code loads a project entry point from,
// with the import that reaches the routing hub from there. An import path is
// relative to the file holding it, so the two locations do not accept the same
// line: under `.claude/`, a bare `@AGENTS.md` names `.claude/AGENTS.md`, which
// no scaffold emits and no session ever loads.
type entryPointLocation struct {
	rel      string
	spelling string
	importRe *regexp.Regexp
}

// entryPointLocations are the places Claude Code loads a project entry point
// from. Both are loaded when both exist, so the hub is reachable as soon as
// any one of them imports it.
var entryPointLocations = []entryPointLocation{
	{rel: "CLAUDE.md", spelling: "@AGENTS.md", importRe: hubImportRe("")},
	{rel: ".claude/CLAUDE.md", spelling: "@../AGENTS.md", importRe: hubImportRe("../")},
}

// hubImportRe matches an import of the routing hub that resolves to the root
// AGENTS.md from a file at the given directory offset. An import is a path
// token, not a line: Claude Code reads `@path` anywhere in the prose, so a
// sentence like "See @AGENTS.md for the rules" routes the session exactly as a
// bare line does. The token must stand alone, because a path run together with
// the text around it is a different path, and one Claude Code would fail to
// load. Code spans and fences are excluded before matching, not here.
func hubImportRe(offset string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)(?:^|[ \t])@(?:\./)?` + regexp.QuoteMeta(offset) + `AGENTS\.md(?:[ \t]|$)`)
}

// planClaudeEntryPoint reports an adopted repository whose Claude Code
// sessions never receive the routing hub, and repairs nothing (PDR-022).
// Claude Code reads CLAUDE.md and not AGENTS.md, so without a bridge the
// adopter's agent lists the lifecycle skills and is never told when to invoke
// them — it holds the manuals with no instruction to open them.
//
// Neither case is a Finding. A missing pointer must not block a carrier
// upgrade: refusing to refresh an adopter's skills until they add a vendor
// file would be a hard stop out of all proportion to a notice.
func planClaudeEntryPoint(root string, result *MigrationPlan) {
	hub := filepath.Join(root, "AGENTS.md")
	var present []entryPointLocation
	for _, loc := range entryPointLocations {
		full := filepath.Join(root, filepath.FromSlash(loc.rel))
		info, err := os.Lstat(full)
		if err != nil {
			continue
		}
		// A symlink to the hub is the vendor's other documented bridge, and
		// reading through it would find AGENTS.md, which of course imports no
		// copy of itself. Only that target routes: a link to anything else is
		// judged on the content it resolves to, like any other file.
		if info.Mode()&fs.ModeSymlink != 0 && linksToHub(full, hub) {
			return
		}
		data, err := os.ReadFile(full)
		if err != nil {
			// The file is there and nothing loads from it — a dangling link,
			// or one the operator cannot read. Reporting it as absent would
			// send them to `clue init`, which skips what already exists.
			present = append(present, loc)
			continue
		}
		if loc.importRe.MatchString(outsideCode(string(data))) {
			return
		}
		present = append(present, loc)
	}
	if len(present) > 0 {
		result.Notices = append(result.Notices, Notice{
			Path:      present[0].rel,
			Migration: MigrationClaudeEntryPoint,
			Message:   fmt.Sprintf("exists but never imports AGENTS.md, so Claude Code reads no routing; add a line containing just `%s` — migration does not edit a file you wrote", present[0].spelling),
		})
		return
	}
	result.Notices = append(result.Notices, Notice{
		Path:      entryPointLocations[0].rel,
		Migration: MigrationClaudeEntryPoint,
		Message:   "absent, so Claude Code reads no routing; run `clue init` to materialize the pointer, which never overwrites an existing file",
	})
}

// releaseCheckRe matches the release check named in the routing hub. The
// subcommand must be its own token, because `clue latest-notes` is a different
// command and reading it as this one would silence the report for a repository
// where no session learns anything. Unlike the entry point's import, this one
// is matched inside code spans as well as outside them: a command is written
// in backticks by every convention this project follows, so excluding them
// would miss every hub that does it correctly.
var releaseCheckRe = regexp.MustCompile(`\bclue latest(?:[^-\w]|$)`)

// planHubReleaseCheck reports an adopted repository whose routing hub never
// asks whether the repository is behind, and repairs nothing (PDR-023).
// Without the line, `clue latest` is a command the adopter has to already know
// about and `clue-upgrade` is a skill invoked by a request nobody makes —
// because nothing told them there was anything to upgrade to.
//
// The hub is the one file Cliewen may never rewrite: it is the adopter's own
// routing prose, and their repo-local conventions live in it. So this is a
// notice, like the entry point's, and for the same reason — refusing to
// refresh an adopter's carriers until they accept a line would be a hard stop
// out of all proportion to what is missing.
func planHubReleaseCheck(root string, result *MigrationPlan) {
	const rel = "AGENTS.md"
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		result.Notices = append(result.Notices, Notice{
			Path:      rel,
			Migration: MigrationHubReleaseCheck,
			Message:   "absent, so no session learns a newer release is available; run `clue init` to materialize the hub, which never overwrites an existing file",
		})
		return
	}
	if releaseCheckRe.Match(data) {
		return
	}
	result.Notices = append(result.Notices, Notice{
		Path:      rel,
		Migration: MigrationHubReleaseCheck,
		Message:   "never asks whether this repository is behind, so no session learns a newer release is available; add a line telling the agent to run `clue latest --quiet` when it starts — migration does not edit your hub",
	})
}

// hubRouteNameRe matches the route instructions a hub scaffolded before
// PDR-064 carries: the stated recommendation and the override trailers. It
// deliberately ignores "simple" and "full" as ordinary words, which a hub the
// adopter wrote is free to use.
var hubRouteNameRe = regexp.MustCompile(`(?i)Recommended route: (?:simple|full)\b|Cliewen-Route:\s*simple\b|Cliewen-Recommendation:\s*full\b`)

// planHubRouteNames reports a routing hub that still tells agents to recommend
// the simple or full route. The generated skills now say direct and tracked,
// so an agent reading both would meet two vocabularies for one rule. Like
// MIG-006 this is a notice: the hub is the adopter's own routing prose, so the
// adopter makes the edit. Override trailers in either spelling keep passing
// CI, but the upgrade workflow resolves every notice, so an upgrade completes
// only once the hub is aligned.
func planHubRouteNames(root string, result *MigrationPlan) {
	const rel = "AGENTS.md"
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil || !hubRouteNameRe.Match(data) {
		return
	}
	result.Notices = append(result.Notices, Notice{
		Path:      rel,
		Migration: MigrationHubRouteNames,
		Message:   "names the simple or full route, which the generated skills now call direct and tracked; replace `Recommended route: simple`/`full` and the `Cliewen-Route: simple`/`Cliewen-Recommendation: full` trailers with `direct`/`tracked` — migration does not edit your hub, and CI accepts either spelling",
	})
}

// scaffoldedConstraintSource identifies a constraint `clue init` emitted, as
// opposed to one the adopter wrote. Only the emitted one carries a promotion
// trigger this project is in a position to say is out of date.
const scaffoldedConstraintSource = "Cliewen methodology (scaffolded by clue init)"

// planPromotedConstraints reports a scaffolded constraint whose register entry
// still says a machine check is pending when this release ships one, and
// repairs nothing (ADR-045).
//
// A stale class here is worse than untidy: `enforcement: agent` is what the OK
// line counts as the promotion backlog, so an adopter is told every run that a
// rule needs a machine that has in fact arrived. The repair is two edits — the
// class, and the promotion trigger that becomes a **Checked by** declaration —
// and the second is prose in a file the adopter owns. Migration reports both
// and writes neither, the same asymmetry MIG-004 through MIG-006 follow.
func planPromotedConstraints(root string, result *MigrationPlan) {
	dir := filepath.Join(root, "docs", "constraints")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		rel := path.Join("docs", "constraints", e.Name())
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		_, inner, ok, err := splitFrontmatter(string(data))
		if err != nil || !ok {
			continue
		}
		var fields map[string]any
		if err := yaml.Unmarshal([]byte(inner), &fields); err != nil {
			continue
		}
		if src, _ := fields["source"].(string); src != scaffoldedConstraintSource {
			continue
		}
		if enforcement, _ := fields["enforcement"].(string); enforcement != "agent" {
			continue
		}
		result.Notices = append(result.Notices, Notice{
			Path:      rel,
			Migration: MigrationPromotedConstraints,
			Message:   "awaits a machine check that `clue validate` now runs; set `enforcement: machine` and replace the promotion trigger with a **Checked by:** declaration — migration does not edit your register",
		})
	}
}

// planLedgerBackfill seeds .clue/id-ledger.yaml the first time a repository
// sees it: one live entry per currently-live corpus ID, with counters
// seeded at each prefix's current maximum, so existing IDs are never
// renumbered (ADR-048, AC-178). It is idempotent by construction: once the
// file exists, Plan reports zero further changes for this migration.
func planLedgerBackfill(root string, result *MigrationPlan) {
	if ledger.Exists(root) {
		return
	}
	c, issues := scanForPlanning(root)
	if len(issues) > 0 {
		return // parse-level problems are corpus.Validate's judgment, not migration's
	}
	l, err := ledger.Load(root)
	if err != nil {
		result.Notices = append(result.Notices, Notice{
			Path:      ledger.DefaultPath,
			Migration: MigrationLedgerBackfill,
			Message:   "could not be read, so no ledger was seeded for this corpus: " + err.Error(),
		})
		return
	}
	// Sorted, because a v2 ledger records events in append order and the
	// backfill's bytes are what an adopter reviews before --apply. Map
	// iteration order would make the same corpus produce a differently
	// ordered file on every run: a preview that does not match the write,
	// a full-file diff on re-run, and — where two branches backfill in
	// parallel — a whole-file conflict that `merge=union` resolves by
	// concatenating both copies into a ledger that no longer parses.
	ids := make([]string, 0, len(c.ByID))
	for id := range c.ByID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		l.MarkLive(id)
	}
	for _, criterion := range corpus.LedgerCriterionIdentities(c) {
		if criterion.Retired {
			l.MarkRetired(criterion.ID)
			continue
		}
		if criterion.Live {
			l.MarkLive(criterion.ID)
		}
	}
	for _, milestone := range corpus.LedgerMilestoneIdentities(c) {
		if milestone.Status == "done" || milestone.Status == "dropped" {
			l.MarkRetired(milestone.ID)
			continue
		}
		l.MarkLive(milestone.ID)
	}
	data, err := l.Bytes()
	if err != nil {
		return
	}
	result.Changes = append(result.Changes, Change{
		Path:        path.Join(".clue", "id-ledger.yaml"),
		Migration:   MigrationLedgerBackfill,
		Description: fmt.Sprintf("seed the identity ledger with %d live id(s) from the current corpus scan", len(c.ByID)),
		Existed:     false,
		After:       data,
	})
}

// planMilestoneLedgerBackfill seeds a milestone identity into a ledger that
// already existed before milestones were covered (ADR-048, P-022/M-092):
// planLedgerBackfill only runs the first time a repository gets a ledger, so
// a repository that adopted the ledger earlier never had every M-xxx table
// row marked and its M counter was never seeded. It reports one entry per
// milestone the ledger does not already carry under any state, leaving
// every other identity untouched, and nothing when the ledger already
// carries every declared milestone.
//
// It skips a ledger this same plan is about to create or rewrite: that path
// (a fresh ledger, or planLedgerEvents converting or repairing one) already
// computes its own complete After bytes for ledger.DefaultPath, and a second
// change to the same path would have Apply preflight both against the same
// on-disk Before and let whichever writes last silently discard the other's
// work. A repository in that rarer combination — still on a version-one
// ledger and missing milestones — backfills its milestones on the migration
// run after the conversion, once the path is no longer also being rewritten.
func planMilestoneLedgerBackfill(root string, result *MigrationPlan) {
	if !ledger.Exists(root) {
		return // a brand-new ledger already covers milestones via planLedgerBackfill
	}
	for _, change := range result.Changes {
		if change.Path == ledger.DefaultPath {
			return
		}
	}
	c, issues := scanForPlanning(root)
	if len(issues) > 0 {
		return // parse-level problems are corpus.Validate's judgment, not migration's
	}
	l, err := ledger.Load(root)
	if err != nil {
		result.Notices = append(result.Notices, Notice{
			Path:      ledger.DefaultPath,
			Migration: MigrationMilestoneLedgerBackfill,
			Message:   "could not be read, so no milestone identities were backfilled: " + err.Error(),
		})
		return
	}
	before, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(ledger.DefaultPath)))
	if err != nil {
		return
	}
	seeded := 0
	for _, milestone := range corpus.LedgerMilestoneIdentities(c) {
		if l.IsUsed(milestone.ID) {
			continue
		}
		seeded++
		if milestone.Status == "done" || milestone.Status == "dropped" {
			l.MarkRetired(milestone.ID)
			continue
		}
		l.MarkLive(milestone.ID)
	}
	if seeded == 0 {
		return
	}
	after, err := l.Bytes()
	if err != nil {
		return
	}
	result.Changes = append(result.Changes, Change{
		Path:        ledger.DefaultPath,
		Migration:   MigrationMilestoneLedgerBackfill,
		Description: fmt.Sprintf("seed %d milestone id(s) missing from the identity ledger", seeded),
		Existed:     true,
		Before:      before,
		After:       after,
	})
}

// planCriterionLedgerBackfill seeds each declared criterion identity that an
// already-existing ledger does not carry, at its own state: retired for a
// tombstone, live otherwise, also for a criterion in a criteria file still at
// draft. Seeding raises the prefix's counter above the number, so the next
// allocation can no longer hand it out. A declared criterion the ledger holds
// only as reserved is promoted to live: the corpus declares it, so it is in
// use, which is also what repairs a reservation the allocator handed out for
// a number that was already declared. Every other identity is left as it is.
//
// Like planMilestoneLedgerBackfill it skips a ledger this same plan already
// creates or rewrites, since two changes to one path would let the later
// write discard the earlier; the next migration run then backfills.
func planCriterionLedgerBackfill(root string, result *MigrationPlan) {
	if !ledger.Exists(root) {
		return // a brand-new ledger already covers criteria via planLedgerBackfill
	}
	for _, change := range result.Changes {
		if change.Path == ledger.DefaultPath {
			return
		}
	}
	c, issues := scanForPlanning(root)
	if len(issues) > 0 {
		return // parse-level problems are corpus.Validate's judgment, not migration's
	}
	l, err := ledger.Load(root)
	if err != nil {
		result.Notices = append(result.Notices, Notice{
			Path:      ledger.DefaultPath,
			Migration: MigrationCriterionLedgerBackfill,
			Message:   "could not be read, so no criterion identities were backfilled: " + err.Error(),
		})
		return
	}
	before, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(ledger.DefaultPath)))
	if err != nil {
		return
	}
	seeded, promoted := 0, 0
	for _, criterion := range corpus.LedgerCriterionIdentities(c) {
		entry, known := l.Lookup(criterion.ID)
		switch {
		case criterion.Retired:
			if !known {
				l.MarkRetired(criterion.ID)
				seeded++
			}
		case !criterion.Live:
			continue
		case !known:
			l.MarkLive(criterion.ID)
			seeded++
		case entry.State == ledger.StateReserved:
			l.MarkLive(criterion.ID)
			promoted++
		}
	}
	if seeded == 0 && promoted == 0 {
		return
	}
	after, err := l.Bytes()
	if err != nil {
		return
	}
	result.Changes = append(result.Changes, Change{
		Path:        ledger.DefaultPath,
		Migration:   MigrationCriterionLedgerBackfill,
		Description: fmt.Sprintf("seed %d criterion id(s) missing from the identity ledger and mark %d reserved one(s) the corpus declares as live", seeded, promoted),
		Existed:     true,
		Before:      before,
		After:       after,
	})
}

// planCompetingWall reports a repository-owned workflow job that runs the
// installed clue binary's validate beside the thin caller. Two walls judge the
// same pull request under different rules, and the older one fails work the
// caller was configured to treat leniently — the failure an adopter upgrading
// across the caller's introduction actually hits (ADR-060).
func planCompetingWall(root string, result *MigrationPlan) {
	dir := filepath.Join(root, ".github", "workflows")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext == ".yml" || ext == ".yaml" {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		var file struct {
			On   yaml.Node `yaml:"on"`
			Jobs map[string]struct {
				Steps []struct {
					Run string `yaml:"run"`
				} `yaml:"steps"`
			} `yaml:"jobs"`
		}
		// A workflow this package cannot parse is not this package's to judge.
		if err := yaml.Unmarshal(data, &file); err != nil {
			continue
		}
		// A reusable workflow is not a wall in the repository that hosts it;
		// it only becomes one where a caller references it.
		if declaresWorkflowCall(file.On) {
			continue
		}
		jobs := make([]string, 0, len(file.Jobs))
		for job := range file.Jobs {
			jobs = append(jobs, job)
		}
		sort.Strings(jobs)
		rel := path.Join(".github/workflows", name)
		for _, job := range jobs {
			for _, step := range file.Jobs[job].Steps {
				if !runsInstalledValidate(step.Run) {
					continue
				}
				result.Findings = append(result.Findings, Finding{Path: rel, Migration: MigrationCompetingWall, Message: fmt.Sprintf("job %q runs clue validate beside the thin CI caller; remove or reconcile it by hand — migration never rewrites a workflow it did not write", job)})
				break
			}
		}
	}
}

// planLegacyDecisionLog reports every legacy row separately so the preview is
// the classification inventory. Presence alone is blocking: only a reviewed
// tracked change can decide whether a row becomes an ADR, PDR, or IDR, amends an
// existing record, or is routine narrative that may be discarded.
func planLegacyDecisionLog(root string, result *MigrationPlan) {
	const rel = "docs/decisions/log.md"
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		result.Findings = append(result.Findings, Finding{Path: rel, Migration: MigrationLegacyDecisionLog, Message: "legacy decision log cannot be read; resolve it before reviewed classification"})
		return
	}

	rows := legacyDecisionRows(string(data))
	if len(rows) == 0 {
		result.Findings = append(result.Findings, Finding{Path: rel, Migration: MigrationLegacyDecisionLog, Message: "legacy decision log remains; remove it in a reviewed tracked change after confirming it contains no durable unclassified choice"})
		return
	}
	for _, row := range rows {
		result.Findings = append(result.Findings, Finding{Path: rel, Migration: MigrationLegacyDecisionLog, Message: "legacy row " + row + " — in a reviewed tracked change classify any future-shaping choice by subject as ADR, PDR, or IDR, account explicitly for narrative, repair references, and remove the log; migration never guesses"})
	}
}

func legacyDecisionRows(text string) []string {
	var rows []string
	inTable := false
	wantDelimiter := false
	for _, line := range strings.Split(text, "\n") {
		cells := legacyTableCells(line)
		if !inTable {
			if wantDelimiter && legacyTableDelimiter(cells) {
				inTable = true
				wantDelimiter = false
				continue
			}
			wantDelimiter = len(cells) >= 2 && strings.EqualFold(strings.TrimSpace(cells[0]), "date") && strings.EqualFold(strings.TrimSpace(cells[1]), "decision")
			continue
		}
		if len(cells) < 2 {
			inTable = false
			continue
		}
		date := strings.TrimSpace(cells[0])
		decision := strings.TrimSpace(cells[1])
		if date == "" || decision == "" {
			continue
		}
		rows = append(rows, date+" — "+decision)
	}
	return rows
}

func legacyTableDelimiter(cells []string) bool {
	if len(cells) < 2 {
		return false
	}
	for _, cell := range cells {
		trimmed := strings.TrimSpace(cell)
		if len(strings.Trim(trimmed, ":")) < 3 || strings.Trim(strings.Trim(trimmed, ":"), "-") != "" {
			return false
		}
	}
	return true
}

// legacyTableCells accepts either Markdown table form and keeps pipes escaped
// or enclosed in a code span inside their cell.
func legacyTableCells(row string) []string {
	var cells []string
	var current strings.Builder
	openTicks := 0
	runes := []rune(strings.TrimSpace(row))
	for i := 0; i < len(runes); i++ {
		switch c := runes[i]; {
		case c == '\\' && i+1 < len(runes):
			current.WriteRune(c)
			i++
			current.WriteRune(runes[i])
		case c == '`':
			run := 1
			for i+run < len(runes) && runes[i+run] == '`' {
				run++
			}
			if openTicks == 0 {
				openTicks = run
			} else if openTicks == run {
				openTicks = 0
			}
			current.WriteString(strings.Repeat("`", run))
			i += run - 1
		case c == '|' && openTicks == 0:
			cells = append(cells, strings.TrimSpace(current.String()))
			current.Reset()
		default:
			current.WriteRune(c)
		}
	}
	cells = append(cells, strings.TrimSpace(current.String()))
	if len(cells) > 0 && cells[0] == "" {
		cells = cells[1:]
	}
	if len(cells) > 0 && cells[len(cells)-1] == "" {
		cells = cells[:len(cells)-1]
	}
	return cells
}

// runsInstalledValidate reports whether a run block invokes the installed clue
// binary's validate. A source build is deliberately excluded: `go run
// ./cmd/clue validate` is how a repository dogfoods its own working tree, not
// a stale vendored wall an upgrade left behind.
func runsInstalledValidate(run string) bool {
	for _, line := range strings.Split(run, "\n") {
		if strings.Contains(line, "go run") || strings.Contains(line, "cmd/clue") {
			continue
		}
		if installedValidateRe.MatchString(line) {
			return true
		}
	}
	return false
}

// declaresWorkflowCall reports whether a workflow's on: trigger includes
// workflow_call in any of the three shapes GitHub accepts — a mapping, a
// sequence, or a bare scalar. Reading only the mapping form would make
// "on: [push, workflow_call]" unparseable into the struct and skip the whole
// file, which would hide exactly the legacy wall this check exists to find.
func declaresWorkflowCall(on yaml.Node) bool {
	switch on.Kind {
	case yaml.MappingNode:
		for i := 0; i < len(on.Content); i += 2 {
			if on.Content[i].Value == "workflow_call" {
				return true
			}
		}
	case yaml.SequenceNode:
		for _, item := range on.Content {
			if item.Value == "workflow_call" {
				return true
			}
		}
	case yaml.ScalarNode:
		return on.Value == "workflow_call"
	}
	return false
}

// linksToHub reports whether an entry point is a symlink resolving to the
// repository's own AGENTS.md. Both sides are resolved, so a checkout reached
// through a link — a worktree, a shared tree — compares equal to itself.
func linksToHub(entry, hub string) bool {
	target, err := filepath.EvalSymlinks(entry)
	if err != nil {
		return false
	}
	resolved, err := filepath.EvalSymlinks(hub)
	if err != nil {
		return false
	}
	return target == resolved
}

// outsideCode blanks the two places Claude Code's import parser does not look
// — fenced code blocks and inline code spans — leaving the prose it does read.
// An import shown as an example must not be mistaken for one that loads:
// reporting a routed repository is noise, while reading an example as the real
// thing leaves the gap unreported, which is the failure this migration exists
// to catch. Line structure is preserved so the caller still matches per line.
func outsideCode(doc string) string {
	lines := strings.Split(strings.ReplaceAll(doc, "\r\n", "\n"), "\n")
	var fence string // the open fence's marker run, empty outside a block
	for i, line := range lines {
		marker := fenceMarker(line)
		if fence == "" {
			if marker != "" {
				fence = marker
				lines[i] = ""
				continue
			}
			lines[i] = blankCodeSpans(line)
			continue
		}
		// Only a fence of the same character and at least the opening
		// length closes the block, so a markdown example wrapped in ````
		// keeps the ``` inside it fenced rather than flipping the state.
		// A closing fence also carries no info string: a ```go line inside
		// a fenced example is content, and reading it as the end of the
		// block would hand the rest of the example back to the matcher as
		// prose — the direction that reports a repository routed when
		// nothing loads.
		if marker != "" && marker[0] == fence[0] && len(marker) >= len(fence) && closesFence(line, marker) {
			fence = ""
		}
		lines[i] = ""
	}
	return strings.Join(lines, "\n")
}

// fenceMarker returns the leading backtick or tilde run of a fence line, or ""
// when the line opens or closes nothing.
func fenceMarker(line string) string {
	trimmed := strings.TrimLeft(line, " \t")
	if trimmed == "" || (trimmed[0] != '`' && trimmed[0] != '~') {
		return ""
	}
	run := len(trimmed) - len(strings.TrimLeft(trimmed, string(trimmed[0])))
	if run < 3 {
		return ""
	}
	return trimmed[:run]
}

// closesFence reports whether a fence line is bare — nothing after its marker
// run but whitespace. Only a bare fence ends a block; a run followed by an
// info string opens one, so inside an open block it is content.
func closesFence(line, marker string) bool {
	rest := strings.TrimLeft(line, " \t")
	return strings.TrimSpace(strings.TrimPrefix(rest, marker)) == ""
}

// blankCodeSpans removes backtick-delimited spans from one line of prose. A
// span closes on a run of the same length, and an unclosed run opens nothing —
// the same reading that makes `@AGENTS.md` in backticks a mention rather than
// an import.
func blankCodeSpans(line string) string {
	var out strings.Builder
	for i := 0; i < len(line); {
		if line[i] != '`' {
			out.WriteByte(line[i])
			i++
			continue
		}
		run := len(line[i:]) - len(strings.TrimLeft(line[i:], "`"))
		if end := strings.Index(line[i+run:], strings.Repeat("`", run)); end >= 0 {
			// A space, not nothing: removing the span outright would join
			// the text on either side into a token neither side wrote.
			out.WriteByte(' ')
			i += run + end + run
			continue
		}
		out.WriteString(line[i : i+run])
		i += run
	}
	return out.String()
}

// planEvidenceExport exposes the new obligation without inventing producer logic.
func planEvidenceExport(root string, result *MigrationPlan) {
	c, scanIssues := corpus.Scan(root)
	if len(scanIssues) > 0 {
		return
	}
	declared, _, _ := corpus.AcceptanceEvidence(c)
	needed := false
	for _, d := range declared {
		if d.Status == "active" && !d.Retired && !d.Draft && d.TestType != "Human" {
			needed = true
		}
	}
	if !needed {
		return
	}
	if _, err := evidence.Load(root); err != nil {
		result.Notices = append(result.Notices, Notice{Path: evidence.DefaultPath, Migration: MigrationEvidenceExport, Message: "establish or regenerate repository-owned evidence export using clue-delta/clue-extract Evidence workflow and .clue/evidence/README.md; migration never fabricates references or rewrites tests: " + err.Error()})
	}
}

// scanForPlanning scans the corpus for planning, reading past the issues the
// plan itself repairs: a folder README with no header gains one under
// MIG-019, so it must not stop the backfills that run in the same plan.
func scanForPlanning(root string) (*corpus.Corpus, []corpus.Issue) {
	c, issues := corpus.Scan(root)
	kept := issues[:0]
	for _, issue := range issues {
		if issue.Msg != corpus.MissingIndexHeader {
			kept = append(kept, issue)
		}
	}
	return c, kept
}

// planIndexHeaders gives every README under docs/ and changes/ without
// frontmatter its type: index header, at any depth (PDR-065). A README this plan already changes, for index
// rows or as a new bootstrap, receives the header in that same change, since
// two changes on one path would overwrite each other at apply time.
func planIndexHeaders(root string, result *MigrationPlan) {
	readmes := []string{"docs/README.md"}
	if entries, err := os.ReadDir(filepath.Join(root, "docs")); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				readmes = append(readmes, path.Join("docs", e.Name(), "README.md"))
			}
		}
	}
	// A README below the taxonomy is a folder README too, and validate holds
	// every one of them to a header.
	seen := map[string]bool{}
	for _, rel := range readmes {
		seen[rel] = true
	}
	for _, rel := range scaffold.HeaderlessReadmes(root) {
		if !seen[rel] {
			readmes = append(readmes, rel)
		}
	}
	planned := map[string]int{}
	for i, change := range result.Changes {
		planned[change.Path] = i
	}
	for _, rel := range readmes {
		if i, ok := planned[rel]; ok {
			change := &result.Changes[i]
			if after := scaffold.WithIndexHeader(string(change.After), rel); after != string(change.After) {
				change.After = []byte(after)
				change.Description += "; add the folder README's type: index header"
			}
			continue
		}
		if hasLinkBoundary(root, rel) {
			continue // the symlinked corpus is already a finding of its own
		}
		before, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			continue // a missing README is validate's report, not migration's
		}
		after := scaffold.WithIndexHeader(string(before), rel)
		if after == string(before) {
			continue
		}
		result.Changes = append(result.Changes, Change{Path: rel, Migration: MigrationIndexHeaders, Description: "add the folder README's type: index header, titled from its first heading", Existed: true, Before: before, After: []byte(after)})
	}
}

// deliveredHeaderTypes names the header each delivered file carries when
// clue init writes it, so a notice can say exactly what to add.
var deliveredHeaderTypes = map[string]string{
	"AGENTS.md":                    "agent-hub",
	"CLAUDE.md":                    "agent-hub",
	".clue/evidence/README.md":     "evidence-guide",
	".clue/evidence/frameworks.md": "evidence-guide",
	".github/cliewen-wall.md":      "checklist",
}

// planDeliveredHeaders reports each delivered file the adopter owns that is
// present without a document header, and writes none of them (PDR-023).
func planDeliveredHeaders(root string, result *MigrationPlan) {
	for _, rel := range corpus.DeliveredMarkdown {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		if gap := corpus.DocumentHeaderGap(string(data)); gap != "" {
			result.Notices = append(result.Notices, Notice{
				Path:      rel,
				Migration: MigrationDeliveredHeaders,
				Message:   gap + "; add a header with `type: " + deliveredHeaderTypes[rel] + "` and the file's title — migration does not edit this file",
			})
		}
	}
}
