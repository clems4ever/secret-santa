package santa_test

// Tests in this file focus on the correctness and fairness of the draw.

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"secretsanta/internal/santa"
	"secretsanta/internal/store"
)

// seeded returns a deterministic, uniformly distributed shuffler so
// statistical tests are reproducible.
func seeded(seed uint64) santa.Shuffler {
	return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)).Shuffle
}

func noShuffle(int, func(i, j int)) {}

func users(n int) []santa.User {
	out := make([]santa.User, n)
	for i := range out {
		out[i] = santa.User{ID: fmt.Sprintf("u%02d", i), Name: fmt.Sprintf("User %d", i)}
	}
	return out
}

// group creates a project owned by members[0] with everyone joined.
func group(t testing.TB, svc *santa.Service, members []santa.User) *santa.Project {
	t.Helper()
	p, err := svc.Create(ctx, members[0], santa.Details{Title: "Group", Description: ""})
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range members[1:] {
		if p, err = svc.Join(ctx, p.ID, m); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func service(shuffle santa.Shuffler) *santa.Service {
	n := 0
	return santa.NewService(store.NewMemory(), func() string { n++; return fmt.Sprintf("p%d", n) }, time.Now, shuffle)
}

// checkDraw asserts every property a correct Secret Santa draw must have.
func checkDraw(t testing.TB, p *santa.Project) {
	t.Helper()
	if err := santa.ValidateAssignments(p.Members, p.Assignments); err != nil {
		t.Fatalf("invalid draw: %v (%v)", err, p.Assignments)
	}
	n := len(p.Members)
	// Single cycle: following the chain from anyone visits everybody once
	// before returning to the start.
	start := p.Members[0].ID
	cur, steps := start, 0
	for {
		cur = p.Assignments[cur]
		steps++
		if cur == start || steps > n {
			break
		}
	}
	if steps != n {
		t.Fatalf("assignment splits into smaller loops (loop of %d among %d): %v", steps, n, p.Assignments)
	}
	// With 3+ people nobody gives to the person who gives to them.
	for giver, receiver := range p.Assignments {
		if p.Assignments[receiver] == giver {
			t.Fatalf("%s and %s drew each other", giver, receiver)
		}
	}
	if !p.Drawn() {
		t.Fatal("drawnAt not set")
	}
}

// cycleKey canonicalises a single-cycle assignment as the order visited from
// the first member.
func cycleKey(p *santa.Project) string {
	start := p.Members[0].ID
	parts := []string{start}
	for cur := p.Assignments[start]; cur != start; cur = p.Assignments[cur] {
		parts = append(parts, cur)
	}
	return strings.Join(parts, ">")
}

func TestDrawIsValidForEveryGroupSize(t *testing.T) {
	shuffle := seeded(1)
	for n := santa.MinMembersToDraw; n <= 60; n++ {
		for range 100 {
			svc := service(shuffle)
			p := group(t, svc, users(n))
			p, err := svc.Draw(ctx, p.ID, "u00")
			if err != nil {
				t.Fatalf("n=%d: %v", n, err)
			}
			checkDraw(t, p)
		}
	}
}

func TestDrawWithProductionShuffler(t *testing.T) {
	for _, n := range []int{3, 4, 7, 25, 500} {
		svc := service(rand.Shuffle)
		p := group(t, svc, users(n))
		p, err := svc.Draw(ctx, p.ID, "u00")
		if err != nil {
			t.Fatal(err)
		}
		checkDraw(t, p)
	}
}

func TestDrawLargeGroup(t *testing.T) {
	svc := service(seeded(2))
	p := group(t, svc, users(2000))
	p, err := svc.Draw(ctx, p.ID, "u00")
	if err != nil {
		t.Fatal(err)
	}
	checkDraw(t, p)
}

// chiSquare returns the chi-square statistic of counts against a uniform
// expectation.
func chiSquare(counts map[string]int, buckets, total int) float64 {
	expected := float64(total) / float64(buckets)
	var x float64
	for _, c := range counts {
		d := float64(c) - expected
		x += d * d / expected
	}
	// Buckets never hit still contribute.
	x += float64(buckets-len(counts)) * expected
	return x
}

// Critical chi-square values at p = 0.00001. The statistical tests are
// deterministic (seeded), so this only guards against an unlucky seed while
// still catching real bias; see TestFairnessChecksDetectBias.
var chiCritical = map[int]float64{3: 25.9, 4: 28.5, 5: 30.9}

// arrangementSkew draws 4 people `trials` times and returns the chi-square of
// how often each of the (4-1)! = 6 possible gift loops came up.
func arrangementSkew(t *testing.T, shuffle santa.Shuffler, trials int) (chi2 float64, counts map[string]int) {
	counts = map[string]int{}
	members := users(4)
	for range trials {
		svc := service(shuffle)
		p := group(t, svc, members)
		p, _ = svc.Draw(ctx, p.ID, "u00")
		checkDraw(t, p)
		counts[cycleKey(p)]++
	}
	return chiSquare(counts, 6, trials), counts
}

// giverSkew returns the worst chi-square, over all givers in a group of n, of
// how often they were assigned each of the other members.
func giverSkew(t *testing.T, shuffle santa.Shuffler, n, trials int) float64 {
	members := users(n)
	counts := map[string]map[string]int{}
	for _, m := range members {
		counts[m.ID] = map[string]int{}
	}
	for range trials {
		svc := service(shuffle)
		p := group(t, svc, members)
		p, _ = svc.Draw(ctx, p.ID, "u00")
		for giver, receiver := range p.Assignments {
			counts[giver][receiver]++
		}
	}
	worst := 0.0
	for giver, c := range counts {
		if c[giver] != 0 {
			t.Fatalf("%s drew themselves", giver)
		}
		worst = max(worst, chiSquare(c, n-1, trials))
	}
	return worst
}

func TestDrawIsUniformOverArrangements(t *testing.T) {
	x, counts := arrangementSkew(t, seeded(3), 60000)
	if len(counts) != 6 {
		t.Fatalf("expected 6 arrangements, saw %d: %v", len(counts), counts)
	}
	if x > chiCritical[5] {
		t.Fatalf("arrangements not uniform (chi²=%.1f): %v", x, counts)
	}
}

func TestEachGiverIsEquallyLikelyToGetAnyoneElse(t *testing.T) {
	for seed := uint64(10); seed < 13; seed++ {
		if x := giverSkew(t, seeded(seed), 5, 40000); x > chiCritical[3] {
			t.Fatalf("seed %d: a giver's receivers are not uniform (chi²=%.1f)", seed, x)
		}
	}
}

// naiveShuffle is the classic broken shuffle (swap with any index), which is
// known to favor some permutations.
func naiveShuffle(r *rand.Rand) santa.Shuffler {
	return func(n int, swap func(i, j int)) {
		for i := range n {
			swap(i, r.IntN(n))
		}
	}
}

func TestFairnessChecksDetectBias(t *testing.T) {
	// Control experiment: the same checks must reject a biased shuffle,
	// otherwise passing them would mean nothing.
	r := rand.New(rand.NewPCG(1, 2))
	if x, counts := arrangementSkew(t, naiveShuffle(r), 60000); x <= chiCritical[5] {
		t.Fatalf("arrangement check missed a biased shuffle (chi²=%.1f): %v", x, counts)
	}
	// Joining everyone into one loop smooths the naive shuffle's bias out
	// of the per-giver view, so that check is exercised with a shuffle that
	// keeps join order 5% of the time (favoring "gift the next joiner").
	sticky := func(n int, swap func(i, j int)) {
		if r.IntN(20) != 0 {
			r.Shuffle(n, swap)
		}
	}
	if x := giverSkew(t, sticky, 5, 40000); x <= chiCritical[3] {
		t.Fatalf("giver check missed a biased shuffle (chi²=%.1f)", x)
	}
}

func TestDrawDoesNotDependOnJoinOrder(t *testing.T) {
	// Owner and first joiner must not be special: with the identity
	// shuffle the loop simply follows join order.
	svc := service(noShuffle)
	p := group(t, svc, []santa.User{{ID: "z"}, {ID: "a"}, {ID: "m"}})
	p, _ = svc.Draw(ctx, p.ID, "z")
	want := map[string]string{"z": "a", "a": "m", "m": "z"}
	if fmt.Sprint(p.Assignments) != fmt.Sprint(want) {
		t.Fatalf("got %v want %v", p.Assignments, want)
	}
}

func TestDrawRules(t *testing.T) {
	svc := service(seeded(5))
	p := group(t, svc, users(2))
	if _, err := svc.Draw(ctx, p.ID, "u00"); !errors.Is(err, santa.ErrNotEnough) {
		t.Fatalf("2 members: %v", err)
	}
	if got, _ := svc.Get(ctx, p.ID); got.Drawn() || got.Assignments != nil {
		t.Fatal("failed draw must not change anything")
	}
	p, _ = svc.Join(ctx, p.ID, santa.User{ID: "u02"})
	if _, err := svc.Draw(ctx, p.ID, "u01"); !errors.Is(err, santa.ErrForbidden) {
		t.Fatalf("member draw: %v", err)
	}
	if _, err := svc.Draw(ctx, "missing", "u00"); !errors.Is(err, santa.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	p, err := svc.Draw(ctx, p.ID, "u00")
	if err != nil {
		t.Fatal(err)
	}
	checkDraw(t, p)
	if _, err := svc.Draw(ctx, p.ID, "u00"); !errors.Is(err, santa.ErrAlreadyDrawn) {
		t.Fatalf("second draw: %v", err)
	}
	if got, _ := svc.Get(ctx, p.ID); fmt.Sprint(got.Assignments) != fmt.Sprint(p.Assignments) {
		t.Fatal("rejected draw changed assignments")
	}
	for _, try := range []func() error{
		func() error { _, err := svc.Join(ctx, p.ID, santa.User{ID: "late"}); return err },
		func() error { _, err := svc.Leave(ctx, p.ID, "u01"); return err },
		func() error { _, err := svc.RemoveMember(ctx, p.ID, "u00", "u02"); return err },
	} {
		if err := try(); !errors.Is(err, santa.ErrAlreadyDrawn) {
			t.Fatalf("membership change after draw: %v", err)
		}
	}
}

func TestDrawRejectsCorruptMembership(t *testing.T) {
	// Duplicate member IDs can only come from corrupt data; the draw must
	// refuse rather than produce a broken assignment.
	st := store.NewMemory()
	dup := santa.User{ID: "a"}
	check(st.Create(ctx, &santa.Project{ID: "x", OwnerID: "a", Members: []santa.User{dup, dup, {ID: "b"}}}))
	svc := santa.NewService(st, nil, time.Now, seeded(6))
	if _, err := svc.Draw(ctx, "x", "a"); !errors.Is(err, santa.ErrInvalidDraw) {
		t.Fatalf("err = %v", err)
	}
	if p, _ := st.Get(ctx, "x"); p.Drawn() {
		t.Fatal("corrupt draw persisted")
	}
}

func TestValidateAssignments(t *testing.T) {
	m := []santa.User{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	cases := map[string]map[string]string{
		"missing":       {"a": "b", "b": "a"},
		"self":          {"a": "a", "b": "c", "c": "b"},
		"duplicate":     {"a": "b", "b": "c", "c": "b"},
		"stranger":      {"a": "b", "b": "c", "c": "z"},
		"unknown giver": {"a": "b", "b": "c", "z": "a"},
	}
	for name, a := range cases {
		if err := santa.ValidateAssignments(m, a); !errors.Is(err, santa.ErrInvalidDraw) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	if err := santa.ValidateAssignments(m, map[string]string{"a": "b", "b": "c", "c": "a"}); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentDrawsProduceExactlyOneResult(t *testing.T) {
	svc := service(rand.Shuffle)
	p := group(t, svc, users(10))
	var wg sync.WaitGroup
	results := make(chan error, 50)
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.Draw(ctx, p.ID, "u00")
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	ok := 0
	for err := range results {
		switch {
		case err == nil:
			ok++
		case !errors.Is(err, santa.ErrAlreadyDrawn):
			t.Fatal(err)
		}
	}
	if ok != 1 {
		t.Fatalf("%d draws succeeded", ok)
	}
	got, _ := svc.Get(ctx, p.ID)
	checkDraw(t, got)
}

func TestJoinsRacingTheDrawStayConsistent(t *testing.T) {
	for range 30 {
		svc := service(rand.Shuffle)
		p := group(t, svc, users(3))
		var wg sync.WaitGroup
		var mu sync.Mutex
		joined := map[string]bool{}
		for i := range 20 {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				u := santa.User{ID: fmt.Sprintf("late%d", i)}
				_, err := svc.Join(ctx, p.ID, u)
				if err != nil && !errors.Is(err, santa.ErrAlreadyDrawn) {
					t.Error(err)
				}
				if err == nil {
					mu.Lock()
					joined[u.ID] = true
					mu.Unlock()
				}
			}(i)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.Draw(ctx, p.ID, "u00"); err != nil {
				t.Error(err)
			}
		}()
		wg.Wait()
		got, _ := svc.Get(ctx, p.ID)
		checkDraw(t, got)
		// Everyone whose join succeeded is part of the draw.
		for id := range joined {
			if _, ok := got.Assignments[id]; !ok {
				t.Fatalf("%s joined but was left out of the draw", id)
			}
		}
		if len(got.Members) != 3+len(joined) {
			t.Fatalf("members %d, joined %d", len(got.Members), len(joined))
		}
	}
}

func TestDrawSurvivesRestart(t *testing.T) {
	path := t.TempDir() + "/db.json"
	st, _ := store.Open(store.OSFileSystem{}, path)
	svc := santa.NewService(st, func() string { return "p" }, time.Now, rand.Shuffle)
	p := group(t, svc, users(6))
	p, _ = svc.Draw(ctx, p.ID, "u00")

	reopened, err := store.Open(store.OSFileSystem{}, path)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := reopened.Get(ctx, "p")
	if fmt.Sprint(got.Assignments) != fmt.Sprint(p.Assignments) || !got.DrawnAt.Equal(*p.DrawnAt) {
		t.Fatalf("draw changed after restart: %v vs %v", got.Assignments, p.Assignments)
	}
	checkDraw(t, got)
}

// --- Redraw ---

func TestRedrawRules(t *testing.T) {
	clock := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	svc := santa.NewService(store.NewMemory(), func() string { return "p" }, func() time.Time { return clock }, seeded(7))
	p := group(t, svc, users(4))
	if _, err := svc.Redraw(ctx, p.ID, "u00"); !errors.Is(err, santa.ErrNotDrawn) {
		t.Fatalf("redraw before draw: %v", err)
	}
	p, _ = svc.Draw(ctx, p.ID, "u00")
	if _, err := svc.Redraw(ctx, p.ID, "u01"); !errors.Is(err, santa.ErrForbidden) {
		t.Fatalf("member redraw: %v", err)
	}
	if _, err := svc.Redraw(ctx, "missing", "u00"); !errors.Is(err, santa.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	clock = clock.Add(time.Hour)
	r, err := svc.Redraw(ctx, p.ID, "u00")
	if err != nil {
		t.Fatal(err)
	}
	checkDraw(t, r)
	if !r.DrawnAt.Equal(clock) {
		t.Fatalf("drawnAt = %v, want %v", r.DrawnAt, clock)
	}
	if fmt.Sprint(r.Assignments) == fmt.Sprint(p.Assignments) {
		t.Fatal("redraw returned the same assignment")
	}
}

func TestRedrawAlwaysChangesAndStaysValid(t *testing.T) {
	for _, tc := range []struct {
		n    int
		seed uint64
	}{{3, 3}, {4, 4}, {5, 5}, {12, 12}} {
		n := tc.n
		svc := service(seeded(tc.seed))
		p := group(t, svc, users(n))
		p, _ = svc.Draw(ctx, p.ID, "u00")
		for i := range 500 {
			next, err := svc.Redraw(ctx, p.ID, "u00")
			if err != nil {
				t.Fatal(err)
			}
			checkDraw(t, next)
			if fmt.Sprint(next.Assignments) == fmt.Sprint(p.Assignments) {
				t.Fatalf("n=%d: redraw %d repeated the previous draw", n, i)
			}
			p = next
		}
	}
}

func TestRedrawFallsBackWhenShufflerIsStuck(t *testing.T) {
	// A shuffler that never changes anything would make rejection
	// sampling loop forever; the fallback still yields a fresh valid draw.
	for _, n := range []int{3, 4, 9} {
		svc := service(noShuffle)
		p := group(t, svc, users(n))
		p, _ = svc.Draw(ctx, p.ID, "u00")
		r, err := svc.Redraw(ctx, p.ID, "u00")
		if err != nil {
			t.Fatal(err)
		}
		checkDraw(t, r)
		if fmt.Sprint(r.Assignments) == fmt.Sprint(p.Assignments) {
			t.Fatalf("n=%d: fallback repeated the previous draw", n)
		}
	}
}

func TestRedrawIsUniformOverTheOtherArrangements(t *testing.T) {
	// From a fixed previous draw of 4 people, the 5 other loops must be
	// equally likely and the previous one impossible.
	const trials = 50000
	shuffle := seeded(8)
	members := users(4)
	counts := map[string]int{}
	var previous string
	for range trials {
		svc := service(noShuffle)
		p := group(t, svc, members)
		p, _ = svc.Draw(ctx, p.ID, "u00") // identity loop u00>u01>u02>u03
		previous = cycleKey(p)
		svc2 := santa.NewService(storeWith(p), nil, time.Now, shuffle)
		r, err := svc2.Redraw(ctx, p.ID, "u00")
		if err != nil {
			t.Fatal(err)
		}
		counts[cycleKey(r)]++
	}
	if counts[previous] != 0 {
		t.Fatalf("previous arrangement repeated %d times", counts[previous])
	}
	if len(counts) != 5 {
		t.Fatalf("expected 5 arrangements, saw %v", counts)
	}
	if x := chiSquare(counts, 5, trials); x > chiCritical[4] {
		t.Fatalf("redraw not uniform (chi²=%.1f): %v", x, counts)
	}
}

func storeWith(p *santa.Project) santa.Store {
	st := store.NewMemory()
	check(st.Create(ctx, p))
	return st
}

func TestConcurrentRedrawsStayValid(t *testing.T) {
	svc := service(rand.Shuffle)
	p := group(t, svc, users(8))
	must(svc.Draw(ctx, p.ID, "u00"))
	var wg sync.WaitGroup
	for range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.Redraw(ctx, p.ID, "u00"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	got, _ := svc.Get(ctx, p.ID)
	checkDraw(t, got)
	if !slices.ContainsFunc(got.Members, func(u santa.User) bool { return u.ID == "u07" }) {
		t.Fatal("members changed")
	}
}

func TestDeleteDrawnGroupIsPersisted(t *testing.T) {
	path := t.TempDir() + "/db.json"
	st, _ := store.Open(store.OSFileSystem{}, path)
	svc := santa.NewService(st, func() string { return "p" }, time.Now, rand.Shuffle)
	p := group(t, svc, users(3))
	must(svc.Draw(ctx, p.ID, "u00"))
	if err := svc.Delete(ctx, p.ID, "u01"); !errors.Is(err, santa.ErrForbidden) {
		t.Fatalf("member delete: %v", err)
	}
	if err := svc.Delete(ctx, p.ID, "u00"); err != nil {
		t.Fatal(err)
	}
	reopened, _ := store.Open(store.OSFileSystem{}, path)
	if _, err := reopened.Get(ctx, "p"); !errors.Is(err, santa.ErrNotFound) {
		t.Fatalf("deleted group came back after restart: %v", err)
	}
}

// oneGiftEach counts gifts directly (independently of ValidateAssignments):
// every member must give exactly one gift and be gifted exactly once, and
// only members may be involved.
func oneGiftEach(members []santa.User, assignments map[string]string) error {
	gives := map[string]int{}
	receives := map[string]int{}
	for giver, receiver := range assignments {
		gives[giver]++
		receives[receiver]++
	}
	for _, m := range members {
		if gives[m.ID] != 1 {
			return fmt.Errorf("%s gives %d gifts, want 1", m.ID, gives[m.ID])
		}
		if receives[m.ID] != 1 {
			return fmt.Errorf("%s is gifted %d times, want 1", m.ID, receives[m.ID])
		}
		delete(gives, m.ID)
		delete(receives, m.ID)
	}
	if len(gives) != 0 || len(receives) != 0 {
		return fmt.Errorf("gifts involve non-members: givers %v, receivers %v", gives, receives)
	}
	return nil
}

func assertOneGiftEach(t *testing.T, label string, members []santa.User, assignments map[string]string) {
	t.Helper()
	if err := oneGiftEach(members, assignments); err != nil {
		t.Fatalf("%s: %v (%v)", label, err, assignments)
	}
}

func TestNobodyIsGiftedTwiceAndEveryoneHasAGiftToGive(t *testing.T) {
	shufflers := map[string]santa.Shuffler{"seeded": seeded(42), "production": rand.Shuffle}
	for name, shuffle := range shufflers {
		for n := santa.MinMembersToDraw; n <= 100; n++ {
			for range 30 {
				svc := service(shuffle)
				members := users(n)
				p := group(t, svc, members)
				p, err := svc.Draw(ctx, p.ID, "u00")
				if err != nil {
					t.Fatal(err)
				}
				assertOneGiftEach(t, fmt.Sprintf("%s draw n=%d", name, n), members, p.Assignments)
			}
		}
	}
}

func TestRedrawsKeepOneGiftEach(t *testing.T) {
	for _, n := range []int{3, 4, 5, 8, 13, 50} {
		svc := service(rand.Shuffle)
		members := users(n)
		p := group(t, svc, members)
		p, _ = svc.Draw(ctx, p.ID, "u00")
		for i := range 200 {
			var err error
			if p, err = svc.Redraw(ctx, p.ID, "u00"); err != nil {
				t.Fatal(err)
			}
			assertOneGiftEach(t, fmt.Sprintf("redraw %d n=%d", i, n), members, p.Assignments)
		}
	}
}

func TestOneGiftEachCheckCatchesBrokenDraws(t *testing.T) {
	// The check itself must reject the mistakes it is meant to catch.
	members := users(3)
	for name, bad := range map[string]map[string]string{
		"someone gifted twice":   {"u00": "u01", "u01": "u02", "u02": "u01"},
		"someone gives nothing":  {"u00": "u01", "u01": "u02"},
		"gift to a non-member":   {"u00": "u01", "u01": "u02", "u02": "zz"},
		"gift from a non-member": {"u00": "u01", "u01": "u02", "u02": "u00", "zz": "u00"},
	} {
		if err := oneGiftEach(members, bad); err == nil {
			t.Errorf("check accepted a broken draw: %s", name)
		}
	}
	if err := oneGiftEach(members, map[string]string{"u00": "u01", "u01": "u02", "u02": "u00"}); err != nil {
		t.Errorf("check rejected a valid draw: %v", err)
	}
}

func TestOrganizerSeesTheWholeDraw(t *testing.T) {
	svc := service(rand.Shuffle)
	members := []santa.User{{ID: "o", Name: "Olga"}, {ID: "b", Name: "Bea"}, {ID: "c", Name: "Cyd"}, {ID: "a", Name: "Abe"}, {ID: "x", Name: "Abe"}}
	p := group(t, svc, members)
	if _, err := svc.Matches(ctx, p.ID, "o"); !errors.Is(err, santa.ErrNotDrawn) {
		t.Fatalf("before the draw: %v", err)
	}
	for round := range 5 {
		if round == 0 {
			p = must(svc.Draw(ctx, p.ID, "o"))
		} else {
			p = must(svc.Redraw(ctx, p.ID, "o"))
		}
		// Asking several times always gives the current draw.
		for range 3 {
			ms, err := svc.Matches(ctx, p.ID, "o")
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]string{}
			names := []string{}
			for _, m := range ms {
				got[m.Giver.ID] = m.Receiver.ID
				names = append(names, m.Giver.Name+"/"+m.Giver.ID)
			}
			if fmt.Sprint(got) != fmt.Sprint(p.Assignments) {
				t.Fatalf("round %d: matches %v, draw %v", round, got, p.Assignments)
			}
			assertOneGiftEach(t, "matches", members, got)
			if strings.Join(names, ",") != "Abe/a,Abe/x,Bea/b,Cyd/c,Olga/o" {
				t.Fatalf("not sorted by giver name: %v", names)
			}
		}
	}
	for _, other := range []string{"b", "stranger"} {
		if _, err := svc.Matches(ctx, p.ID, other); !errors.Is(err, santa.ErrForbidden) {
			t.Fatalf("%s: %v", other, err)
		}
	}
	if _, err := svc.Matches(ctx, "missing", "o"); !errors.Is(err, santa.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
}

func TestMatchesRejectsCorruptDraw(t *testing.T) {
	// Only reachable with corrupt data: a giver whose receiver isn't a member.
	st := store.NewMemory()
	now := time.Now()
	check(st.Create(ctx, &santa.Project{ID: "x", OwnerID: "u00", Members: users(1),
		Assignments: map[string]string{"u00": "gone"}, DrawnAt: &now}))
	if _, err := santa.NewService(st, nil, time.Now, noShuffle).Matches(ctx, "x", "u00"); !errors.Is(err, santa.ErrInvalidDraw) {
		t.Fatalf("err = %v", err)
	}
}
