package ui

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"k8s.io/apimachinery/pkg/types"

	"github.com/fmidev/kubetin/internal/cluster"
	"github.com/fmidev/kubetin/internal/model"
)

const fixtureCommit = "0123456789abcdef0123456789abcdef01234567"

func bundleSummary(desired, ready int, nonReady ...cluster.BundleNonReady) cluster.BundleSummary {
	return cluster.BundleSummary{Known: true, DesiredReady: desired, Ready: ready, NonReady: nonReady}
}

// bundlesFixture is a Fleet manager with every list synced: a failing
// bundle, a drifted one, one whose agent went silent while Fleet still
// says Ready, and healthy ones.
func bundlesFixture(edit func(*Model)) func(*Model) {
	return func(m *Model) {
		now := time.Now()
		apply := func(ev cluster.BundleEvent) {
			ev.Context = "alpha"
			m.bundles.apply(ev)
		}
		for _, r := range []string{"bundles", "bundledeployments", "gitrepos", "clusters"} {
			apply(cluster.BundleEvent{Kind: cluster.BundleSynced, Resource: r})
		}
		for _, c := range []cluster.BundleCluster{
			{Namespace: "fleet-default", Name: "c-edge-a", UID: "c-a", DisplayName: "edge-a", AgentLastSeen: now.Add(-5 * time.Minute)},
			{Namespace: "fleet-default", Name: "c-edge-b", UID: "c-b", DisplayName: "edge-b", AgentLastSeen: now.Add(-104 * 24 * time.Hour)},
			{Namespace: "fleet-local", Name: "local", UID: "c-l", AgentLastSeen: now.Add(-time.Minute)},
		} {
			apply(cluster.BundleEvent{UID: c.UID, Cluster: &c})
		}
		for _, b := range []cluster.Bundle{
			{Namespace: "fleet-default", Name: "platform-ingress", UID: "b-ingress", Repo: "platform", Commit: fixtureCommit,
				State: "ErrApplied", Summary: bundleSummary(2, 1, cluster.BundleNonReady{
					Name: "fleet-default/c-edge-a", State: "ErrApplied", Message: "install failed: timed out"}),
				Conditions: []cluster.BundleCondition{{Type: "Ready", Status: "False", Message: "ErrApplied(1) [Cluster fleet-default/c-edge-a]"}},
				CreatedAt:  now.Add(-48 * time.Hour)},
			{Namespace: "fleet-default", Name: "platform-dns", UID: "b-dns", Repo: "platform", Commit: fixtureCommit,
				Summary: bundleSummary(2, 2), CreatedAt: now.Add(-48 * time.Hour)},
			{Namespace: "fleet-default", Name: "fleet-agent-c-edge-a", UID: "b-agent", Summary: bundleSummary(1, 1)},
			{Namespace: "fleet-local", Name: "monitoring", UID: "b-mon", Repo: "infra", Commit: fixtureCommit,
				State: "Modified", Summary: bundleSummary(1, 0), Paused: true},
			{Namespace: "fleet-local", Name: "healthy", UID: "b-ok", Repo: "infra", Summary: bundleSummary(1, 1)},
		} {
			apply(cluster.BundleEvent{UID: b.UID, Bundle: &b})
		}
		deploy := func(uid, bundleNs, bundle, clusterNs, clusterName, state string) cluster.BundleDeployment {
			return cluster.BundleDeployment{UID: types.UID(uid), Namespace: "cluster-" + clusterName, Name: bundle,
				BundleNamespace: bundleNs, BundleName: bundle, ClusterNamespace: clusterNs, ClusterName: clusterName,
				State: state, Release: "apps/" + bundle + ":3",
				Resources: cluster.BundleResourceCounts{Known: true, DesiredReady: 2, Ready: 2}}
		}
		failed := deploy("d-1", "fleet-default", "platform-ingress", "fleet-default", "c-edge-a", "ErrApplied")
		failed.Conditions = []cluster.BundleCondition{{Type: "Deployed", Status: "False", Message: "install failed: timed out"}}
		failed.NotReady = []cluster.BundleObjectStatus{{Kind: "Deployment", Namespace: "ingress", Name: "controller", Message: "Available: 0/1"}}
		drifted := deploy("d-5", "fleet-local", "monitoring", "fleet-local", "local", "Modified")
		drifted.Modified = []cluster.BundleModifiedObject{{Kind: "ConfigMap", Namespace: "mon", Name: "rules", Patched: true}}
		for _, d := range []cluster.BundleDeployment{
			failed,
			deploy("d-2", "fleet-default", "platform-ingress", "fleet-default", "c-edge-b", "Ready"),
			deploy("d-3", "fleet-default", "platform-dns", "fleet-default", "c-edge-a", "Ready"),
			deploy("d-4", "fleet-default", "platform-dns", "fleet-default", "c-edge-b", "Ready"),
			drifted,
			deploy("d-6", "fleet-local", "healthy", "fleet-local", "local", "Ready"),
			deploy("d-7", "fleet-default", "fleet-agent-c-edge-a", "fleet-default", "c-edge-a", "Ready"),
		} {
			apply(cluster.BundleEvent{UID: d.UID, Deployment: &d})
		}
		for _, r := range []cluster.GitRepo{
			{Namespace: "fleet-default", Name: "platform", UID: "g-1", Commit: fixtureCommit},
			{Namespace: "fleet-local", Name: "infra", UID: "g-2", Commit: fixtureCommit,
				Conditions: []cluster.BundleCondition{{Type: "Stalled", Status: "True", Message: "fatal: could not read from remote repository"}}},
		} {
			apply(cluster.BundleEvent{UID: r.UID, GitRepo: &r})
		}
		m.cursor = "b-ingress"
		if edit != nil {
			edit(m)
		}
	}
}

func bundlesModel(edit func(*Model)) Model {
	m := New("alpha", model.NewStore(), []string{"alpha", "beta"})
	m.width, m.height = 160, 40
	m.view = ViewBundles
	bundlesFixture(edit)(&m)
	return m
}

func plainView(m Model) string { return ansiRE.ReplaceAllString(m.View(), "") }

func TestBundlesSortWorstFirst(t *testing.T) {
	m := bundlesModel(nil)
	want := []types.UID{"b-ingress", "b-mon", "b-dns", "b-agent", "b-ok"}
	if got := m.visibleUIDs(); !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

// Fleet still calls a bundle Ready when the agent that reported it went
// silent months ago. The view must not.
func TestBundleReadyFromASilentAgentIsStale(t *testing.T) {
	m := bundlesModel(nil)
	idx := m.bundleIndex()
	v := idx.view(m.bundles.items["b-dns"], time.Now())
	if v.state != "Stale" || !v.problem || !slices.Equal(v.where, []string{"edge-b"}) {
		t.Fatalf("got %+v", v)
	}
	m.cursor = "b-dns"
	out := plainView(m)
	for _, want := range []string{"agents silent: edge-b 14w", "agent silent 14w, state as last reported"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestBundleStateDerivation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		b      cluster.Bundle
		silent bool
		want   string
	}{
		{"fleet state wins", cluster.Bundle{State: "OutOfSync", Summary: bundleSummary(1, 1)}, true, "OutOfSync"},
		{"no status yet", cluster.Bundle{}, false, "Unknown"},
		{"targets nothing", cluster.Bundle{Summary: bundleSummary(0, 0)}, false, "No targets"},
		{"short of ready without a state", cluster.Bundle{Summary: bundleSummary(2, 1)}, false, "NotReady"},
		{"ready", cluster.Bundle{Summary: bundleSummary(2, 2)}, false, "Ready"},
		{"explicit ready with no targets", cluster.Bundle{State: "Ready", Summary: bundleSummary(0, 0)}, false, "No targets"},
		{"no targets are not stale", cluster.Bundle{State: "Ready", Summary: bundleSummary(0, 0)}, true, "No targets"},
		{"ready for an older spec", cluster.Bundle{Summary: bundleSummary(1, 1), Generation: 3, ObservedGeneration: 2}, false, "Updating"},
		{"ready from a silent agent", cluster.Bundle{State: "Ready", Summary: bundleSummary(1, 1)}, true, "Stale"},
	} {
		if got := bundleState(tc.b, tc.silent); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
	if bundleRank("SomethingNew") <= bundleRank("Ready") {
		t.Error("an unknown Fleet state ranked as healthy")
	}
}

func TestBundleDetailSaysWhereAndWhy(t *testing.T) {
	out := plainView(bundlesModel(func(m *Model) { m.width = 240 }))
	for _, want := range []string{
		"fleet-default/platform-ingress",
		"Deployed: install failed: timed out · Deployment ingress/controller: Available: 0/1",
		"apps/platform-ingress:3",
		"✕ repo fleet-local/infra @0123456: Stalled: fatal: could not read from remote repository",
		"repos platform @0123456",
		"Modified (paused)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

// Without BundleDeployments the bundle's own summary still says where,
// and the view says what it can't show.
func TestBundleWhereWithoutDeployments(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Model)
		gap  string
	}{
		{"forbidden", func(m *Model) {
			delete(m.bundles.synced, "bundledeployments")
			m.bundles.apply(cluster.BundleEvent{Kind: cluster.BundleUnavailable, Resource: "bundledeployments",
				Reason: cluster.BundleForbidden, Detail: "list bundledeployments denied"})
		}, "per-cluster detail unknown (list bundledeployments denied)"},
		{"watched in one namespace", func(m *Model) {
			m.bundles.synced["bundledeployments"] = "fleet-default"
		}, "per-cluster detail only in fleet-default"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := bundlesModel(tc.edit)
			v := m.bundleIndex().view(m.bundles.items["b-ingress"], time.Now())
			if !v.problem || !slices.Equal(v.where, []string{"edge-a"}) || len(v.targets) != 0 {
				t.Fatalf("got %+v", v)
			}
			out := plainView(m)
			for _, want := range []string{tc.gap, "install failed: timed out", "ErrApplied(1) [Cluster fleet-default/c-edge-a]", "5m ago"} {
				if !strings.Contains(out, want) {
					t.Errorf("missing %q in:\n%s", want, out)
				}
			}
		})
	}
}

func TestBundlesViewExplainsAMissingWatch(t *testing.T) {
	for _, tc := range []struct {
		reason cluster.BundleUnavailableReason
		detail string
		want   string
	}{
		{cluster.BundleNoAPI, "", "this cluster doesn't serve fleet.cattle.io bundles"},
		{cluster.BundleForbidden, "watch bundles denied", "Can't watch Rancher Fleet bundles: watch bundles denied"},
		{cluster.BundleCheckFailed, "discovery: connection refused", "Couldn't check for Rancher Fleet, retrying: discovery: connection refused"},
	} {
		m := New("alpha", model.NewStore(), []string{"alpha"})
		m.width, m.height, m.view = 160, 30, ViewBundles
		m = updateTableModel(m, BundleEventMsg{Context: "alpha", Kind: cluster.BundleUnavailable,
			Resource: "bundles", Reason: tc.reason, Detail: tc.detail})
		if out := plainView(m); !strings.Contains(out, tc.want) {
			t.Errorf("missing %q in:\n%s", tc.want, out)
		}
	}

	m := New("alpha", model.NewStore(), []string{"alpha"})
	m.width, m.height, m.view = 160, 30, ViewBundles
	if out := plainView(m); !strings.Contains(out, "syncing bundles") {
		t.Errorf("unsynced view doesn't say so:\n%s", out)
	}
	// A check that failed and then recovered.
	m = updateTableModel(m, BundleEventMsg{Context: "alpha", Kind: cluster.BundleUnavailable,
		Resource: "bundles", Reason: cluster.BundleCheckFailed, Detail: "timeout"})
	m = updateTableModel(m, BundleEventMsg{Context: "alpha", Kind: cluster.BundleSynced, Resource: "bundles"})
	if out := plainView(m); strings.Contains(out, "retrying") || !strings.Contains(out, "no bundles in this cluster") {
		t.Errorf("synced didn't supersede the failure:\n%s", out)
	}
}

func TestBundleTextCannotReachTheTerminal(t *testing.T) {
	m := bundlesModel(func(m *Model) {
		d := m.bundles.deployments["d-1"]
		d.Conditions = []cluster.BundleCondition{{Type: "Deployed", Status: "False", Message: "boom\x1b]0;pwned\x07\x1b[2J\nsecond line"}}
		d.Release = "apps/x:1\x1b[31m"
		d.State = "ErrApplied\x1b[5m"
		m.bundles.deployments["d-1"] = d
		b := m.bundles.items["b-ingress"]
		b.State = "ErrApplied\x1b]0;t\x07"
		m.bundles.items["b-ingress"] = b
		r := m.bundles.repos["g-2"]
		r.Conditions[0].Message = "fatal\x1b]8;;http://x\x07"
		m.bundles.repos["g-2"] = r
	})
	out := m.View()
	for _, bad := range []string{"\x1b]", "\x07", "\x1b[2J", "\x1b[31m", "\x1b[5m"} {
		if strings.Contains(out, bad) {
			t.Errorf("output carries %q", bad)
		}
	}
	target := m.bundleIndex().view(m.bundles.items["b-ingress"], time.Now()).targets[0]
	if got := targetWhy(target, time.Now()); got != "Deployed: boom ]0;pwned [2J second line · Deployment ingress/controller: Available: 0/1" {
		t.Errorf("why = %q", got)
	}
}

func TestBundleKeysAndSelection(t *testing.T) {
	m := New("alpha", model.NewStore(), []string{"alpha"})
	m.width, m.height = 160, 40
	bundlesFixture(func(m *Model) { m.cursor = "" })(&m)
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("7")})
	m = updated.(Model)
	if m.view != ViewBundles || m.cursor != "b-ingress" {
		t.Fatalf("7: view %v cursor %q", m.view, m.cursor)
	}
	sortKey := m.sortKey
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")})
	if m = updated.(Model); m.sortKey != sortKey {
		t.Fatal("s cycled the pod sort from the bundles view")
	}
	ref, ok := m.refForCursor()
	if !ok || ref.Group != "fleet.cattle.io" || ref.Resource != "bundles" || ref.Kind != "Bundle" ||
		ref.Namespace != "fleet-default" || ref.Name != "platform-ingress" {
		t.Fatalf("describe ref %+v", ref)
	}
	if !slices.Equal(actionsFor("Bundle"), []Action{ActDescribe, ActEvents}) {
		t.Fatal("bundles gained an action")
	}

	// A bundle arriving while nothing is selected is selected, so the
	// detail pane has something to explain.
	m.cursor = ""
	m = updateTableModel(m, BundleEventMsg{Context: "alpha", UID: "b-new", Bundle: &cluster.Bundle{UID: "b-new", Name: "new"}})
	if m.cursor == "" {
		t.Fatal("no bundle selected")
	}
	m = updateTableModel(m, BundleEventMsg{Context: "beta", UID: "b-foreign", Bundle: &cluster.Bundle{UID: "b-foreign"}})
	if _, ok := m.bundles.items["b-foreign"]; ok {
		t.Fatal("applied another cluster's bundle")
	}
	m.focusContext("beta")
	if len(m.bundles.items)+len(m.bundles.deployments)+len(m.bundles.synced) != 0 {
		t.Fatal("focus change kept the previous cluster's bundles")
	}
}

// The detail pane can't scroll, so what it cuts must be the healthy
// clusters. These sort ahead of the failing edge-a and silent edge-b by
// name.
func TestBundleDetailOverflowCutsHealthyClusters(t *testing.T) {
	m := bundlesModel(func(m *Model) {
		for i := range 30 {
			uid := types.UID(fmt.Sprintf("d-many-%d", i))
			m.bundles.apply(cluster.BundleEvent{UID: uid, Deployment: &cluster.BundleDeployment{UID: uid,
				BundleNamespace: "fleet-default", BundleName: "platform-ingress",
				ClusterNamespace: "fleet-default", ClusterName: fmt.Sprintf("c-%02d", i), State: "Ready"}})
		}
	})
	out := plainView(m)
	if !regexp.MustCompile(`\+\d+ more clusters`).MatchString(out) {
		t.Errorf("no overflow line:\n%s", out)
	}
	failing := strings.Index(out, "Deployed: install failed: timed out")
	silent := strings.Index(out, "agent silent 14w")
	healthy := strings.Index(out, "c-00")
	if failing < 0 || silent < failing || (healthy >= 0 && healthy < silent) {
		t.Errorf("targets not worst first (failing %d, silent %d, healthy %d):\n%s", failing, silent, healthy, out)
	}
}

// Every watch the bundles lean on is accounted for until it has synced
// everywhere: a Ready bundle can't vouch for agents nobody has listed.
func TestBundleStripDisclosesCoverage(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Model)
		want string
	}{
		{"still syncing", func(m *Model) {
			for _, r := range []string{"bundledeployments", "clusters", "gitrepos"} {
				delete(m.bundles.synced, r)
			}
		}, "partial: per-cluster detail still syncing · agent check-ins still syncing · repos still syncing"},
		{"one namespace each", func(m *Model) {
			m.bundles.synced["clusters"] = "fleet-default"
			m.bundles.synced["gitrepos"] = "fleet-local"
		}, "partial: agent check-ins only in fleet-default · repos only in fleet-local"},
		{"unavailable", func(m *Model) {
			delete(m.bundles.synced, "clusters")
			m.bundles.apply(cluster.BundleEvent{Kind: cluster.BundleUnavailable, Resource: "clusters", Reason: cluster.BundleNoAPI})
		}, "partial: agent check-ins unknown (not served)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if out := plainView(bundlesModel(tc.edit)); !strings.Contains(out, tc.want) {
				t.Errorf("missing %q in:\n%s", tc.want, out)
			}
		})
	}
	if out := plainView(bundlesModel(nil)); strings.Contains(out, "partial:") {
		t.Errorf("full coverage reported as partial:\n%s", out)
	}
}

// Failing repos give way to the warnings, and the ones that don't fit
// are still named.
func TestBundleStripKeepsWarningsOverRepos(t *testing.T) {
	m := bundlesModel(func(m *Model) {
		delete(m.bundles.synced, "clusters")
		for i := range 20 {
			uid := types.UID(fmt.Sprintf("g-bad-%d", i))
			m.bundles.apply(cluster.BundleEvent{UID: uid, GitRepo: &cluster.GitRepo{UID: uid,
				Namespace: "fleet-local", Name: fmt.Sprintf("bad-%02d", i), Error: true, Message: "auth failed"}})
		}
	})
	strip := m.bundleStrip(time.Now(), 200, 5)
	plain := make([]string, len(strip))
	for i, l := range strip {
		plain[i] = ansiRE.ReplaceAllString(l, "")
	}
	if len(strip) != 5 ||
		!strings.Contains(plain[0], "agents silent: edge-b") ||
		!strings.Contains(plain[1], "repo fleet-local/bad-00: auth failed") ||
		!strings.Contains(plain[2], "repo fleet-local/bad-01: auth failed") ||
		!strings.Contains(plain[3], "19 more repos failing: fleet-local/bad-02 · fleet-local/bad-03") ||
		!strings.Contains(plain[4], "partial: agent check-ins still syncing") {
		t.Fatalf("strip:\n%s", strings.Join(plain, "\n"))
	}

	for limit, want := range map[int][]string{
		0: nil,
		1: {"agents silent"},
		2: {"agents silent", "partial:"},
		3: {"agents silent", "21 repos failing: fleet-local/bad-00", "partial:"},
	} {
		got := m.bundleStrip(time.Now(), 200, limit)
		if len(got) != len(want) {
			t.Fatalf("limit %d: %d lines", limit, len(got))
		}
		for i, w := range want {
			if !strings.Contains(ansiRE.ReplaceAllString(got[i], ""), w) {
				t.Errorf("limit %d line %d = %q, want %q", limit, i, got[i], w)
			}
		}
	}

	// Room to spare: every failing repo, then the healthy ones; the
	// healthy line goes first when there isn't.
	full := bundlesModel(nil)
	if got := full.bundleStrip(time.Now(), 200, 10); len(got) != 3 || !strings.Contains(got[2], "repos platform @0123456") {
		t.Errorf("strip with room: %q", got)
	}
	if got := full.bundleStrip(time.Now(), 200, 2); len(got) != 2 || !strings.Contains(got[1], "repo fleet-local/infra") {
		t.Errorf("strip without room for healthy repos: %q", got)
	}
	for _, mm := range []Model{m, full} {
		for limit := range 25 {
			if got := mm.bundleStrip(time.Now(), 200, limit); len(got) > limit {
				t.Fatalf("limit %d: %d lines", limit, len(got))
			}
		}
	}
}

// An agent goes silent with no event at all. The order must follow.
func TestBundleOrderFollowsAnAgentGoingSilent(t *testing.T) {
	m := bundlesModel(func(m *Model) {
		c := m.bundles.clusters["c-b"]
		c.AgentLastSeen = time.Now()
		m.bundles.clusters["c-b"] = c
	})
	if got := m.visibleUIDs(); !slices.Equal(got, []types.UID{"b-ingress", "b-mon", "b-agent", "b-dns", "b-ok"}) {
		t.Fatalf("order = %v", got)
	}
	c := m.bundles.clusters["c-b"]
	c.AgentLastSeen = time.Now().Add(-2 * agentSilentAfter)
	m.bundles.clusters["c-b"] = c
	if got := m.visibleUIDs(); !slices.Equal(got, []types.UID{"b-ingress", "b-mon", "b-dns", "b-agent", "b-ok"}) {
		t.Fatalf("order after silence = %v", got)
	}
}

// Fleet's bundle status lags its deployments: while the controller
// catches up, a bundle can still claim Ready over a target that is
// ErrApplied right now. The table is worst-first, so the live target
// state has to win — otherwise the broken bundle sinks to the bottom.
func TestBundleStateFollowsAFailingTarget(t *testing.T) {
	m := bundlesModel(func(m *Model) {
		b := m.bundles.items["b-agent"]
		b.State = "Ready"
		b.Summary = bundleSummary(1, 1)
		m.bundles.items["b-agent"] = b
		d := m.bundles.deployments["d-7"] // b-agent's only target, on c-edge-a
		d.State = "ErrApplied"
		m.bundles.deployments["d-7"] = d
	})
	v := m.bundleIndex().view(m.bundles.items["b-agent"], time.Now())
	if v.state != "ErrApplied" || !v.problem {
		t.Fatalf("got state=%q problem=%v, want ErrApplied with a problem", v.state, v.problem)
	}
	order := m.visibleUIDs()
	if slices.Index(order, "b-agent") > slices.Index(order, "b-dns") {
		t.Fatalf("a failing target did not lift its bundle above Stale: %v", order)
	}
}

// The silent-agents line prints DisplayName when set, so it must sort
// on the name it prints — resource names order differently.
func TestSilentAgentsSortedAsDisplayed(t *testing.T) {
	now := time.Now()
	m := New("alpha", model.NewStore(), []string{"alpha"})
	m.width, m.height = 200, 40
	for _, c := range []cluster.BundleCluster{
		{Namespace: "fleet-default", Name: "zulu", UID: "c-z", DisplayName: "Alpha", AgentLastSeen: now.Add(-2 * time.Hour)},
		{Namespace: "fleet-default", Name: "alpha", UID: "c-a", DisplayName: "Zulu", AgentLastSeen: now.Add(-3 * time.Hour)},
	} {
		m.bundles.apply(cluster.BundleEvent{UID: c.UID, Cluster: &c})
	}
	strip := m.bundleStrip(now, 200, 4)
	if len(strip) == 0 {
		t.Fatal("no strip lines")
	}
	plain := ansiRE.ReplaceAllString(strip[0], "")
	if !strings.Contains(plain, "agents silent") {
		t.Fatalf("first strip line is not the agents line: %q", plain)
	}
	if strings.Index(plain, "Alpha") > strings.Index(plain, "Zulu") {
		t.Errorf("agents line not in displayed order: %q", plain)
	}
}

// WHERE flags a target because Fleet hasn't reported its state yet;
// the detail row has to explain that instead of showing a bare dash.
func TestDetailExplainsUnreportedState(t *testing.T) {
	m := bundlesModel(func(m *Model) {
		m.bundles.apply(cluster.BundleEvent{UID: "b-pending", Bundle: &cluster.Bundle{
			Namespace: "fleet-default", Name: "brand-new", UID: "b-pending"}})
		m.bundles.apply(cluster.BundleEvent{UID: "d-pending", Deployment: &cluster.BundleDeployment{
			UID: "d-pending", Namespace: "cluster-c-edge-a", Name: "brand-new",
			BundleNamespace: "fleet-default", BundleName: "brand-new",
			ClusterNamespace: "fleet-default", ClusterName: "c-edge-a"}})
		m.cursor = "b-pending"
	})
	out := plainView(m)
	if !strings.Contains(out, "no status reported yet") {
		t.Errorf("detail doesn't explain the unreported state:\n%s", out)
	}
}

// Fleet v0.13 copies a failing bundle's Ready condition onto the
// GitRepo without setting display.error: a rendering failure — no
// bundle deployments exist for the table to show — lives only there.
func TestRepoTroubleCatchesReadyFalseOnly(t *testing.T) {
	r := cluster.GitRepo{Namespace: "fleet-default", Name: "platform",
		Conditions: []cluster.BundleCondition{{Type: "Ready", Status: "False",
			Message: "error looking up GitRepository"}}}
	if got := repoTrouble(r); !strings.Contains(got, "error looking up GitRepository") {
		t.Errorf("repoTrouble = %q, want the Ready message", got)
	}
	// A repo whose deployments fail carries the story on display.error;
	// that stays the preferred explanation.
	r.Error, r.Message = true, "install failed"
	if got := repoTrouble(r); got != "install failed" {
		t.Errorf("repoTrouble = %q, want the display message", got)
	}
	// Ready is healthy.
	r = cluster.GitRepo{Name: "platform",
		Conditions: []cluster.BundleCondition{{Type: "Ready", Status: "True"}}}
	if got := repoTrouble(r); got != "" {
		t.Errorf("repoTrouble = %q, want healthy", got)
	}
}
