package portfolio

import (
	"time"

	"github.com/rkapps/fin-tracker-backend-go/internal/domain"
)

func (p Portfolio) saveData(uid string, asumys []*domain.AccountSummary, actvs []*domain.Activity,
	lots []*domain.ActivityLot, glEntries []*domain.GLEntry,
) error {

	plog := p.logger.Child("save")

	plog.Info("SaveData", "Activities", len(actvs))
	plog.Info("SaveData", "ActivityLots", len(lots))
	plog.Info("SaveData", "GlEntries", len(glEntries))

	ids := []string{}

	// clear and delete activitysummaries
	clear(ids)
	oasumys, err := p.accountsStorage.GetAccountSummaries(uid)
	if err != nil {
		return err
	}
	for _, oasum := range oasumys {
		ids = append(ids, oasum.ID)
	}
	p.accountsStorage.DeleteAccountSummaries(ids)

	clear(ids)
	// get and delete activities
	oactvs, _ := p.accountsStorage.GetActivities(uid)
	for _, oactv := range oactvs {
		ids = append(ids, oactv.ID)
	}
	p.accountsStorage.DeleteActivities(ids)
	if len(actvs) > 0 {
		err = p.accountsStorage.SaveActivities(actvs)
		if err != nil {
			plog.Error("SaveData", "SaveActivities", err)
			return err
		}

	}

	// clear and delete activitylogs
	clear(ids)
	olots, _ := p.accountsStorage.GetActivityLots(uid)
	for _, olot := range olots {
		ids = append(ids, olot.ID)
	}

	err = p.accountsStorage.DeleteActivityLots(ids)
	if err != nil {
		return err
	}

	err = p.accountsStorage.SaveAccountSummaries(asumys)
	if err != nil {
		return err
	}

	err = p.accountsStorage.SaveActivityLots(lots)

	//Gl entries
	oglEntries, _ := p.accountsStorage.GetGlEntries(uid, []string{}, time.Time{}, time.Time{})
	clear(ids)
	for _, entry := range oglEntries {
		ids = append(ids, entry.ID)
	}
	err = p.accountsStorage.DeleteGlEntries(ids)
	if err != nil {
		return err
	}
	p.accountsStorage.SaveGlEntries(glEntries)

	return err
}
