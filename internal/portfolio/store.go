package portfolio

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"reflect"
	"time"

	"github.com/rkapps/fin-tracker-backend-go/internal/domain"
)

func (p Portfolio) saveData(uid string, asumys []*domain.AccountSummary, actvs []*domain.Activity,
	lots []*domain.ActivityLot, glEntries []*domain.GLEntry) error {

	plog := p.logger.Child("save")
	plog.Info("SaveData", "Activities", len(actvs), "ActivityLots", len(lots), "GlEntries", len(glEntries))

	// Activities
	oactvs, err := p.accountsStorage.GetActivities(uid)
	if err != nil {
		return fmt.Errorf("get activities: %w", err)
	}
	up, del := diffByID(oactvs, actvs, func(a *domain.Activity) string { return a.ID }, actvHash)
	plog.Info("SaveData", "Activities changed", len(up), "removed", len(del))
	if len(up) > 0 {
		if err := p.accountsStorage.SaveActivities(up); err != nil {
			return fmt.Errorf("save activities: %w", err)
		}
	}
	if len(del) > 0 {
		if err := p.accountsStorage.DeleteActivities(del); err != nil {
			return fmt.Errorf("delete activities: %w", err)
		}
	}

	// Lots (id = activityId + "-" + seq)
	olots, err := p.accountsStorage.GetActivityLots(uid)
	if err != nil {
		return fmt.Errorf("get lots: %w", err)
	}
	lup, ldel := diffByID(olots, lots, func(l *domain.ActivityLot) string { return l.ID }, lotHash)
	plog.Info("SaveData", "ActivityLots changed", len(lup), "removed", len(ldel))

	if len(lup) > 0 {
		if err := p.accountsStorage.SaveActivityLots(lup); err != nil {
			return fmt.Errorf("save lots: %w", err)
		}
	}
	if len(ldel) > 0 {
		if err := p.accountsStorage.DeleteActivityLots(ldel); err != nil {
			return fmt.Errorf("delete lots: %w", err)
		}
	}

	// GL entries (id = lot id)
	oentries, err := p.accountsStorage.GetGlEntries(uid, nil, time.Time{}, time.Time{})
	if err != nil {
		return fmt.Errorf("get gl entries: %w", err)
	}
	gup, gdel := diffByID(oentries, glEntries, func(e *domain.GLEntry) string { return e.ID }, glHash)
	plog.Info("SaveData", "Gl Entries changed", len(gup), "removed", len(gdel))

	if len(gup) > 0 {
		if err := p.accountsStorage.SaveGlEntries(gup); err != nil {
			return fmt.Errorf("save gl entries: %w", err)
		}
	}
	if len(gdel) > 0 {
		if err := p.accountsStorage.DeleteGlEntries(gdel); err != nil {
			return fmt.Errorf("delete gl entries: %w", err)
		}
	}

	// Account summaries (small, but same pattern)
	oas, err := p.accountsStorage.GetAccountSummaries(uid)
	if err != nil {
		return fmt.Errorf("get summaries: %w", err)
	}
	sup, sdel := diffByID(oas, asumys, func(s *domain.AccountSummary) string { return s.ID }, sumHash)
	if len(sup) > 0 {
		if err := p.accountsStorage.SaveAccountSummaries(sup); err != nil {
			return fmt.Errorf("save summaries: %w", err)
		}
	}
	if len(sdel) > 0 {
		if err := p.accountsStorage.DeleteAccountSummaries(sdel); err != nil {
			return fmt.Errorf("delete summaries: %w", err)
		}
	}
	return nil
}

// Generic diff: returns docs to write and ids to delete.
func diffByID[T any](old, fresh []T, id func(T) string, hash func(T) string) (upserts []T, deleteIDs []string) {
	oldHash := make(map[string]string, len(old))
	oldByID := make(map[string]T, len(old)) // new: keep the old docs for the debug output
	for _, o := range old {
		oldHash[id(o)] = hash(o)
		oldByID[id(o)] = o
	}

	logged := 0 // limit the output
	seen := make(map[string]struct{}, len(fresh))
	for _, f := range fresh {
		k := id(f)
		seen[k] = struct{}{}
		h, ok := oldHash[k]
		if !ok || h != hash(f) {
			upserts = append(upserts, f)

			// debug: show what differs for the first few changed docs
			if ok && logged < 1 {
				slog.Warn("DIFF", "id", k, "fields", diffFields(oldByID[k], f))
				ob, _ := json.Marshal(oldByID[k])
				nb, _ := json.Marshal(f)
				slog.Warn("DIFF", "id", k, "old", string(ob), "new", string(nb))
				logged++
			}
		}
	}
	for k := range oldHash {
		if _, ok := seen[k]; !ok {
			deleteIDs = append(deleteIDs, k)
		}
	}
	return
}

// Hash everything except volatile fields. Pass a copy with those cleared.
func hashOf(v any) string {
	b, _ := json.Marshal(v)
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func actvHash(a *domain.Activity) string {
	c := *a
	// c.CreatedAt, c.UpdatedAt = time.Time{}, time.Time{} // if the model has these
	return hashOf(c)
}

func lotHash(l *domain.ActivityLot) string {
	c := *l
	// c.UpdatedAt = time.Time{} // only clear fields that differ between runs
	return hashOf(c)
}

func glHash(e *domain.GLEntry) string {
	c := *e
	// GLEntry has no per-run fields unless you stamp one; CreatedAt/TaxDate come from the
	// activity date, so they stay in the hash (a changed tax date should rewrite the entry)
	c.CreatedAt = time.Time{}
	return hashOf(c)
}

func sumHash(s *domain.AccountSummary) string {
	c := *s
	// c.UpdatedAt = time.Time{} // if the summary has one
	return hashOf(c)
}

func diffFields(a, b any) map[string][2]any {
	toMap := func(v any) map[string]any {
		bs, _ := json.Marshal(v)
		var m map[string]any
		_ = json.Unmarshal(bs, &m)
		return m
	}
	am, bm := toMap(a), toMap(b)
	out := map[string][2]any{}
	for k, av := range am {
		if !reflect.DeepEqual(av, bm[k]) {
			out[k] = [2]any{av, bm[k]}
		}
	}
	for k, bv := range bm {
		if _, ok := am[k]; !ok {
			out[k] = [2]any{nil, bv}
		}
	}
	return out
}
