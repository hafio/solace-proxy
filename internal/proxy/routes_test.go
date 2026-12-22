package proxy

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// sniRoute returns a route that the server name host selects. An empty host
// is a route that no name selects: a listener's own route or an SNI default.
func sniRoute(name, host string) model.RouteSpec {
	return model.RouteSpec{Name: model.RouteName(name), Host: host, VPN: "orders", Target: model.DefaultTarget()}
}

// ordersRef is the route table's entry of a route that sniRoute built.
func ordersRef(index int, listener, route string) RouteRef {
	return RouteRef{
		Index:   model.RouteIndex(index),
		ID:      model.RouteID{Listener: model.ListenerName(listener), Route: model.RouteName(route)},
		Selects: model.RouteSelection{VPN: "orders", Target: model.DefaultTarget()},
	}
}

// sniRouteListener returns a tcps listener with an sni block: the two
// policies, the default route (nil for none) and the SNI routes.
func sniRouteListener(name, bind string, noSNI, unknownSNI model.SNIAction, def *model.RouteSpec,
	routes ...model.RouteSpec) model.ListenerSpec {
	l := model.ListenerSpec{Name: model.ListenerName(name), Bind: bind, Protocol: model.ProtocolTCPS, BackendPort: 55443}
	l.SNI = &model.SNIPolicy{PeekTimeout: 5 * time.Second, NoSNI: noSNI, UnknownSNI: unknownSNI, Default: def}
	l.Routes = routes
	return l
}

// routePlainListener returns a tcp listener without an sni block; its one
// route is named "main".
func routePlainListener(name, bind string) model.ListenerSpec {
	l := model.ListenerSpec{Name: model.ListenerName(name), Bind: bind, Protocol: model.ProtocolTCP, BackendPort: 55555}
	l.Routes = []model.RouteSpec{sniRoute("main", "")}
	return l
}

// routeTableFor builds the tables of listeners and returns the one on bind.
func routeTableFor(t testing.TB, bind string, listeners ...model.ListenerSpec) *RouteTable {
	t.Helper()
	tables, err := NewRouteTables(listeners, nil)
	if err != nil {
		t.Fatalf("NewRouteTables: %v", err)
	}
	table, ok := tables.ForBind(bind)
	if !ok {
		t.Fatalf("no table on bind %q", bind)
	}
	return table
}

// TestRouteTableSingleRoute checks a listener without SNI: every connection
// takes its one route, nothing is peeked and no result label is given.
func TestRouteTableSingleRoute(t *testing.T) {
	const bind = "0.0.0.0:55555"
	table := routeTableFor(t, bind, routePlainListener("orders-smf", bind))
	if table.SNI() || table.PeekTimeout() != 0 || table.Listener() != "orders-smf" || table.Bind() != bind {
		t.Errorf("SNI %v, peek timeout %v, listener %q, bind %q; want a plain table of orders-smf on %s",
			table.SNI(), table.PeekTimeout(), table.Listener(), table.Bind(), bind)
	}
	want := RouteDecision{Route: ordersRef(0, "orders-smf", "main")}
	for _, p := range []PeekResult{{}, {Kind: HelloSNI, ServerName: "x.a.b"}, {Kind: HelloNoSNI}, {Kind: HelloTimeout}} {
		if got := table.Decide(p); got != want || !got.Routed() {
			t.Errorf("Decide(kind %d) = %+v, want the single route %+v", p.Kind, got, want)
		}
	}
}

// TestRouteTableWildcard checks the lookup of design 6.3: an exact match on
// the lower-cased name first, then the wildcard table, where "*.a.b" matches
// exactly one extra label; names compare without case, in ASCII only. An
// empty route means the name is unknown.
func TestRouteTableWildcard(t *testing.T) {
	const bind = "0.0.0.0:55443"
	table := routeTableFor(t, bind, sniRouteListener("tls-shared", bind, model.SNIReject, model.SNIReject, nil,
		sniRoute("wild", "*.a.b"),
		sniRoute("exact", "exact.a.b"),
		sniRoute("orders", "orders.msg.example.com"),
		sniRoute("payments", "*.Pay.Example.COM"),
		sniRoute("kelvin", "k.x.test"),
	))
	cases := []struct{ name, route string }{
		{"x.a.b", "wild"},
		{"a.b", ""},
		{"x.y.a.b", ""},
		{"X.A.B", "wild"},
		{"x.A.b", "wild"},
		{"exact.a.b", "exact"},
		{"EXACT.a.B", "exact"},
		{"x.exact.a.b", ""},
		{"orders.msg.example.com", "orders"},
		{"Orders.MSG.Example.Com", "orders"},
		{"x.orders.msg.example.com", ""},
		{"msg.example.com", ""},
		{"eu.pay.example.com", "payments"},
		{"EU.PAY.EXAMPLE.COM", "payments"},
		{"pay.example.com", ""},
		{"a.eu.pay.example.com", ""},
		{".a.b", ""},
		{"xa.b", ""},
		{"x.a.b.", ""},
		{"b", ""},
		{"x.", ""},
		{"k.x.test", "kelvin"},
		{"K.x.test", "kelvin"},
		// U+212A, the Kelvin sign, lower-cases to "k" in Unicode; it is not
		// the configured name.
		{"\u212a.x.test", ""},
		// The one extra label of a wildcard match is a DNS label: 1 to 63
		// bytes of letters, digits and "-", neither first nor last a "-".
		{"x-9.a.b", "wild"},
		{"9.a.b", "wild"},
		{strings.Repeat("x", 63) + ".a.b", "wild"},
		{strings.Repeat("x", 64) + ".a.b", ""},
		{strings.Repeat("x", 60000) + ".a.b", ""},
		{"*.a.b", ""},
		{"-.a.b", ""},
		{"-x.a.b", ""},
		{"x-.a.b", ""},
		{"x y.a.b", ""},
		{"x_y.a.b", ""},
		{"x\x00y.a.b", ""},
		{"\u00e4.a.b", ""},
		{"x\xff.a.b", ""},
	}
	for _, tc := range cases {
		d := table.Decide(PeekResult{Kind: HelloSNI, ServerName: tc.name})
		switch {
		case tc.route == "":
			if want := (RouteDecision{Reject: model.RejectUnknownSNI, Result: model.PeekUnknownSNI}); d != want {
				t.Errorf("%q: %+v, want the unknown name rejected", tc.name, d)
			}
		case !d.Routed() || string(d.Route.ID.Route) != tc.route || d.Result != model.PeekMatched:
			t.Errorf("%q: %+v, want route %q matched", tc.name, d, tc.route)
		}
	}
}

// TestSNILower checks that only the ASCII letters change.
func TestSNILower(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},
		{"orders.msg.example.com", "orders.msg.example.com"},
		{"ORDERS", "orders"},
		{"a.B-9.Z", "a.b-9.z"},
		{"@AZ[`az{", "@az[`az{"},
		{"\u00c4.A", "\u00c4.a"},
		{"\u212a", "\u212a"},
		{"A\xff\xfeB", "a\xff\xfeb"},
	}
	for _, tc := range cases {
		if got := sniLower(tc.in); got != tc.want {
			t.Errorf("sniLower(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestRouteTablePolicies checks `no_sni` and `unknown_sni` with both of their
// values, and that every decision carries labels of the fixed lists: they
// are recorded through the recording Recorder, which refuses any other.
func TestRouteTablePolicies(t *testing.T) {
	const bind = "0.0.0.0:55443"
	def := sniRoute("fallback", "")
	fallback := ordersRef(1, "tls-shared", "fallback")
	orders := ordersRef(0, "tls-shared", "orders")

	for _, noSNI := range model.AllSNIActions() {
		for _, unknownSNI := range model.AllSNIActions() {
			t.Run("no_sni "+noSNI.String()+", unknown_sni "+unknownSNI.String(), func(t *testing.T) {
				table := routeTableFor(t, bind, sniRouteListener("tls-shared", bind, noSNI, unknownSNI, &def,
					sniRoute("orders", "orders.msg.example.com")))

				wantNoSNI := RouteDecision{Reject: model.RejectNoSNI, Result: model.PeekNoSNI}
				if noSNI == model.SNIDefault {
					wantNoSNI = RouteDecision{Route: fallback, Result: model.PeekNoSNI}
				}
				wantUnknown := RouteDecision{Reject: model.RejectUnknownSNI, Result: model.PeekUnknownSNI}
				if unknownSNI == model.SNIDefault {
					wantUnknown = RouteDecision{Route: fallback, Result: model.PeekUnknownSNI}
				}
				cases := []struct {
					name string
					peek PeekResult
					want RouteDecision
				}{
					{"no sni", PeekResult{Kind: HelloNoSNI}, wantNoSNI},
					{"unknown sni", PeekResult{Kind: HelloSNI, ServerName: "other.example.com"}, wantUnknown},
					{"known sni", PeekResult{Kind: HelloSNI, ServerName: "orders.msg.example.com"},
						RouteDecision{Route: orders, Result: model.PeekMatched}},
					{"timeout", PeekResult{Kind: HelloTimeout},
						RouteDecision{Reject: model.RejectPeekTimeout, Result: model.PeekTimeout}},
					{"not tls", PeekResult{Kind: HelloNotTLS},
						RouteDecision{Reject: model.RejectNotTLS, Result: model.PeekNotTLS}},
					{"zero result", PeekResult{},
						RouteDecision{Reject: model.RejectNotTLS, Result: model.PeekNotTLS}},
					{"kind out of range", PeekResult{Kind: HelloKind(200), ServerName: "orders.msg.example.com"},
						RouteDecision{Reject: model.RejectNotTLS, Result: model.PeekNotTLS}},
				}
				rec := testkit.NewRecorder()
				rejects := 0
				for _, tc := range cases {
					got := table.Decide(tc.peek)
					if got != tc.want {
						t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
					}
					if got.Routed() != (tc.want.Reject == "") {
						t.Errorf("%s: Routed() = %v with reject reason %q", tc.name, got.Routed(), got.Reject)
					}
					rec.Inc(model.CounterSNIPeek, "tls-shared", got.Result.String())
					if !got.Routed() {
						rejects++
						rec.Inc(model.CounterConnectionRejects, "tls-shared", got.Reject.String())
					}
				}
				if v := rec.Violations(); len(v) != 0 {
					t.Errorf("labels outside the fixed lists: %v", v)
				}
				if got := len(rec.Calls()); got != len(cases)+rejects {
					t.Errorf("%d recorded calls, want %d", got, len(cases)+rejects)
				}
			})
		}
	}
}

// TestRouteTablesFollowRouteIDs checks that the indexes of the tables are
// the positions of model.RouteIDs, the one definition of the route-table
// order, so that an index finds its route in a snapshot (design 5, 11), and
// that each entry carries what its route selects, the SNI default included
// (E52).
func TestRouteTablesFollowRouteIDs(t *testing.T) {
	def := sniRoute("fallback", "")
	def.VPN, def.Target = "fallback-vpn", model.Target{Site: "standby", Node: model.SelectorActive}
	listeners := []model.ListenerSpec{
		routePlainListener("orders-smf", "0.0.0.0:55555"),
		sniRouteListener("tls-shared", "0.0.0.0:55443", model.SNIDefault, model.SNIReject, &def,
			sniRoute("orders", "orders.msg.example.com"), sniRoute("payments", "*.pay.example.com")),
		sniRouteListener("tls-strict", "0.0.0.0:55444", model.SNIReject, model.SNIReject, nil,
			sniRoute("audit", "audit.msg.example.com")),
		routePlainListener("audit-smf", "0.0.0.0:55556"),
	}
	// Without a VPN and with the zero target, which is the default one.
	listeners[3].Routes[0].VPN, listeners[3].Routes[0].Target = "", model.Target{}
	tables, err := NewRouteTables(listeners, nil)
	if err != nil {
		t.Fatalf("NewRouteTables: %v", err)
	}
	all := tables.Tables()
	if len(all) != len(listeners) {
		t.Fatalf("%d tables for %d listeners", len(all), len(listeners))
	}
	var got []RouteRef
	for i, table := range all {
		if table.Listener() != listeners[i].Name || table.Bind() != listeners[i].Bind {
			t.Errorf("table %d is %q on %q, want config order", i, table.Listener(), table.Bind())
		}
		if byBind, ok := tables.ForBind(listeners[i].Bind); !ok || byBind != table {
			t.Errorf("ForBind(%q) does not give table %d", listeners[i].Bind, i)
		}
		got = append(got, table.Routes()...)
	}

	ids := model.RouteIDs(listeners)
	if len(got) != len(ids) {
		t.Fatalf("%d routes in the tables, model.RouteIDs has %d", len(got), len(ids))
	}
	orders := model.RouteSelection{VPN: "orders", Target: model.DefaultTarget()}
	selects := []model.RouteSelection{
		orders, orders, orders,
		{VPN: "fallback-vpn", Target: model.Target{Site: "standby", Node: model.SelectorActive}},
		orders,
		{Target: model.DefaultTarget()},
	}
	snap := model.NewInitialSnapshot(ids)
	for i, ref := range got {
		if int(ref.Index) != i || ref.ID != ids[i] {
			t.Errorf("route %d is %v at index %d, want %v", i, ref.ID, ref.Index, ids[i])
		}
		if ref.Selects != selects[i] {
			t.Errorf("route %d selects %+v, want %+v", i, ref.Selects, selects[i])
		}
		if view, ok := snap.Route(ref.Index); !ok || view.ID != ref.ID {
			t.Errorf("index %d of the snapshot is %v, the table says %v", ref.Index, view.ID, ref.ID)
		}
	}

	shared, _ := tables.ForBind("0.0.0.0:55443")
	if !shared.SNI() || shared.PeekTimeout() != 5*time.Second {
		t.Errorf("SNI %v with peek timeout %v, want an SNI table with 5s", shared.SNI(), shared.PeekTimeout())
	}
	// The SNI default comes after the listener's routes: index 3 here.
	if d := shared.Decide(PeekResult{Kind: HelloNoSNI}); d.Route != got[3] || d.Route.ID.Route != "fallback" {
		t.Errorf("the default policy gives %+v, want %+v", d.Route, got[3])
	}
	if d := shared.Decide(PeekResult{Kind: HelloSNI, ServerName: "eu.pay.example.com"}); d.Route != got[2] {
		t.Errorf("the wildcard route is %+v, want %+v", d.Route, got[2])
	}
	if _, ok := tables.ForBind("0.0.0.0:1"); ok {
		t.Error("ForBind found a table on a bind address no listener has")
	}

	// The accessors hand out copies.
	all[0] = nil
	routes := shared.Routes()
	routes[0] = RouteRef{}
	if tables.Tables()[0] == nil || shared.Routes()[0] == (RouteRef{}) {
		t.Error("a change to a returned slice reached the tables")
	}
}

// TestRouteTablesKeepNothingOfTheInput checks that a table is immutable once
// built: changing the settings it was built from does not change it.
func TestRouteTablesKeepNothingOfTheInput(t *testing.T) {
	const bind = "0.0.0.0:55443"
	def := sniRoute("fallback", "")
	listeners := []model.ListenerSpec{sniRouteListener("tls-shared", bind, model.SNIReject, model.SNIReject, &def,
		sniRoute("orders", "orders.msg.example.com"))}
	table := routeTableFor(t, bind, listeners...)
	known := PeekResult{Kind: HelloSNI, ServerName: "orders.msg.example.com"}
	before := []RouteDecision{table.Decide(known), table.Decide(PeekResult{Kind: HelloNoSNI})}

	listeners[0].Name = "renamed"
	listeners[0].Routes[0] = sniRoute("moved", "moved.example.com")
	listeners[0].SNI.NoSNI = model.SNIDefault
	listeners[0].SNI.PeekTimeout = time.Second
	listeners[0].SNI.Default.Name = "other"

	after := []RouteDecision{table.Decide(known), table.Decide(PeekResult{Kind: HelloNoSNI})}
	for i := range before {
		if before[i] != after[i] {
			t.Errorf("decision %d changed from %+v to %+v with the input", i, before[i], after[i])
		}
	}
	if table.Listener() != "tls-shared" || table.PeekTimeout() != 5*time.Second {
		t.Errorf("listener %q, peek timeout %v changed with the input", table.Listener(), table.PeekTimeout())
	}
}

// TestRouteTablesBuildErrors checks every fault that fails the build: the
// error names the listener and the fix, and no table set is returned.
func TestRouteTablesBuildErrors(t *testing.T) {
	const reject, def = model.SNIReject, model.SNIDefault
	orders := sniRoute("orders", "orders.msg.example.com")
	plain := routePlainListener("orders-smf", "0.0.0.0:55555")
	noRoute := plain
	noRoute.Routes = nil
	twoRoutes := plain
	twoRoutes.Routes = []model.RouteSpec{sniRoute("a", ""), sniRoute("b", "")}
	sameBind := routePlainListener("audit-smf", "0.0.0.0:55555")
	shared := func(noSNI, unknownSNI model.SNIAction, routes ...model.RouteSpec) model.ListenerSpec {
		return sniRouteListener("tls-shared", "0.0.0.0:55443", noSNI, unknownSNI, nil, routes...)
	}
	noTimeout := shared(reject, reject, orders)
	noTimeout.SNI.PeekTimeout = 0

	cases := []struct {
		name      string
		listeners []model.ListenerSpec
		want      []string
	}{
		{"no sni and no route", []model.ListenerSpec{noRoute},
			[]string{`"orders-smf"`, "0 routes", "exactly one route"}},
		{"no sni and two routes", []model.ListenerSpec{twoRoutes},
			[]string{`"orders-smf"`, "2 routes", "exactly one route"}},
		{"peek timeout not set", []model.ListenerSpec{noTimeout},
			[]string{`"tls-shared"`, "sni.peek_timeout 0s", "1s or more"}},
		{"sni route without a host", []model.ListenerSpec{shared(reject, reject, orders, sniRoute("nameless", ""))},
			[]string{`"tls-shared"`, `"nameless"`, "has no host"}},
		{"two routes with one host", []model.ListenerSpec{shared(reject, reject, orders, sniRoute("again", "Orders.MSG.example.com"))},
			[]string{`"orders" and "again"`, `host "orders.msg.example.com"`}},
		{"two routes with one wildcard", []model.ListenerSpec{shared(reject, reject, sniRoute("a", "*.a.b"), sniRoute("b", "*.A.B"))},
			[]string{`"a" and "b"`, `host "*.a.b"`}},
		{"host that is only a star", []model.ListenerSpec{shared(reject, reject, orders, sniRoute("star", "*"))},
			[]string{`"tls-shared"`, `sni route "star" has host "*"`, "wildcard"}},
		{"wildcard without a name", []model.ListenerSpec{shared(reject, reject, sniRoute("star", "*."))},
			[]string{`has host "*."`, "wildcard"}},
		{"star inside the name", []model.ListenerSpec{shared(reject, reject, sniRoute("star", "a.*.b"))},
			[]string{`has host "a.*.b"`, "wildcard"}},
		{"two wildcard labels", []model.ListenerSpec{shared(reject, reject, sniRoute("star", "*.*.b"))},
			[]string{`has host "*.*.b"`, "wildcard"}},
		{"star glued to a label", []model.ListenerSpec{shared(reject, reject, sniRoute("star", "*a.b"))},
			[]string{`has host "*a.b"`, "wildcard"}},
		{"no_sni default without a default", []model.ListenerSpec{shared(def, reject, orders)},
			[]string{`"tls-shared"`, `sni.no_sni "default"`, "no sni.default"}},
		{"unknown_sni default without a default", []model.ListenerSpec{shared(reject, def, orders)},
			[]string{`"tls-shared"`, `sni.unknown_sni "default"`, "no sni.default"}},
		{"no_sni is not a policy", []model.ListenerSpec{shared("", reject, orders)},
			[]string{`sni.no_sni ""`, "not a policy", `"reject" or "default"`}},
		{"unknown_sni is not a policy", []model.ListenerSpec{shared(reject, "drop", orders)},
			[]string{`sni.unknown_sni "drop"`, "not a policy"}},
		{"two listeners on one bind", []model.ListenerSpec{plain, sameBind},
			[]string{`"orders-smf" and "audit-smf"`, `both bind "0.0.0.0:55555"`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tables, err := NewRouteTables(tc.listeners, nil)
			if err == nil {
				t.Fatal("the build succeeded")
			}
			if tables != nil {
				t.Error("a failed build returned tables")
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q, want it to contain %q", err, w)
				}
			}
		})
	}
}

// TestRouteTableStore checks the swap: the store never gives nil, and a swap
// returns the set it replaced.
func TestRouteTableStore(t *testing.T) {
	empty := NewRouteTableStore(nil)
	if got := empty.Load(); got == nil || len(got.Tables()) != 0 {
		t.Fatalf("a store built from nil gives %v, want an empty set", got)
	}
	if _, ok := empty.Load().ForBind("0.0.0.0:55555"); ok {
		t.Error("the empty set has a table")
	}

	first, err := NewRouteTables([]model.ListenerSpec{routePlainListener("orders-smf", "0.0.0.0:55555")}, nil)
	if err != nil {
		t.Fatalf("NewRouteTables: %v", err)
	}
	second, err := NewRouteTables(nil, nil)
	if err != nil {
		t.Fatalf("NewRouteTables: %v", err)
	}
	store := NewRouteTableStore(first)
	if store.Load() != first {
		t.Error("the store does not give the set it was built with")
	}
	if old := store.Swap(second); old != first || store.Load() != second {
		t.Error("Swap did not return the first set and publish the second")
	}
	if old := store.Swap(nil); old != second || store.Load() == nil || len(store.Load().Tables()) != 0 {
		t.Error("Swap(nil) did not return the second set and publish an empty one")
	}
}

// TestRouteTableStoreConcurrentSwap swaps two generations of tables while
// connections load them: each load gives one whole generation, whose table
// answers for that generation. The race detector watches the swap.
func TestRouteTableStoreConcurrentSwap(t *testing.T) {
	const bind = "0.0.0.0:55443"
	generation := func(route string) *RouteTables {
		tables, err := NewRouteTables([]model.ListenerSpec{sniRouteListener("tls-shared", bind,
			model.SNIReject, model.SNIReject, nil, sniRoute(route, "orders.msg.example.com"))}, nil)
		if err != nil {
			t.Fatalf("NewRouteTables: %v", err)
		}
		return tables
	}
	blue, green := generation("blue"), generation("green")
	store := NewRouteTableStore(blue)
	hello := PeekResult{Kind: HelloSNI, ServerName: "orders.msg.example.com"}

	const rounds = 2000
	var wg sync.WaitGroup
	for reader := 0; reader < 4; reader++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < rounds; i++ {
				tables := store.Load()
				want := model.RouteName("blue")
				if tables == green {
					want = "green"
				}
				table, ok := tables.ForBind(bind)
				if !ok || (tables != blue && tables != green) {
					t.Error("a load gave a set that is neither generation")
					return
				}
				if d := table.Decide(hello); d.Route.ID.Route != want {
					t.Errorf("the %s generation routes to %q", want, d.Route.ID.Route)
					return
				}
			}
		}()
	}
	for i := 0; i < rounds; i++ {
		if i%2 == 0 {
			store.Swap(green)
		} else {
			store.Swap(blue)
		}
	}
	wg.Wait()
}
