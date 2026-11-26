package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/rkapps/fin-tracker-backend-go/cmd/common/logger"
	"github.com/rkapps/fin-tracker-backend-go/internal/core"
	"github.com/rkapps/fin-tracker-backend-go/internal/domain"
	"github.com/rkapps/fin-tracker-backend-go/internal/dto"
	"github.com/rkapps/fin-tracker-backend-go/internal/portfolio"
	"github.com/rkapps/fin-tracker-backend-go/internal/storage"
	"github.com/rkapps/fin-tracker-backend-go/internal/utils"
	"github.com/shopspring/decimal"
)

type PortfolioService struct {
	userStorage         storage.UserStorageService
	accountsStorage     storage.AccountStorageService
	tickersService      TickersService
	providerStorage     storage.ProviderStorageService
	cryptoStorage       storage.CryptoStorageService
	syncRegistry        core.SyncRegistry
	transformerRegistry core.TransformerRegistry
	encryptionService   core.EncryptionService // Encrypt/Decrypt
	logConfig           *logger.Config
	logger              *logger.Logger
}

func NewPortfolioService(
	userStorage storage.UserStorageService,
	accountsStroage storage.AccountStorageService,
	tickersService TickersService,
	providerStorage storage.ProviderStorageService,
	cryptoStorage storage.CryptoStorageService,
	syncRegistry core.SyncRegistry,
	transformerRegistry core.TransformerRegistry,
	encryptionService core.EncryptionService,
	logConfig *logger.Config,

) PortfolioService {
	plog := logConfig.For("portfolio.service")
	return PortfolioService{
		userStorage:         userStorage,
		accountsStorage:     accountsStroage,
		tickersService:      tickersService,
		providerStorage:     providerStorage,
		cryptoStorage:       cryptoStorage,
		syncRegistry:        syncRegistry,
		transformerRegistry: transformerRegistry,
		encryptionService:   encryptionService,
		logConfig:           logConfig,
		logger:              plog,
	}
}

// portfolio service
func (p PortfolioService) ForUser(uid string) PortfolioService {
	p.logger = p.logger.With("uid", uid)
	return p
}

func (p PortfolioService) GetSummary(uid string) ([]*domain.AccountSummary, error) {
	return p.accountsStorage.GetAccountSummaries(uid)
}

func (p PortfolioService) GetHoldings(uid string, category string, atype string, acctIds []string) ([]*dto.HoldingResponse, error) {

	hldgs := []*dto.HoldingResponse{}
	var err error
	user, err := p.userStorage.GetUser(uid)
	if err != nil {
		return hldgs, nil
	}

	accts, err := p.accountsStorage.GetAccounts(uid)
	if err != nil {
		return hldgs, nil
	}

	lots, err := p.accountsStorage.GetActivityLots(uid)
	if err != nil {
		return hldgs, nil
	}
	p.logger.Info("GetHoldings", "lots", len(lots), "ticker storage", p.tickersService.storage)
	ahldgs, err := core.GetHoldings(p.tickersService.storage, p.logger, false, accts, acctIds, lots)
	for _, hldg := range ahldgs {
		if hldg.MktValue.LessThan(user.MinAccountBalance) {
			continue
		}
		hldgs = append(hldgs, hldg)
	}

	return hldgs, err

}

func (p PortfolioService) GetHoldingLots(uid string, accountId string, symbol string) ([]dto.ActivityLotResponse, error) {

	lots := []dto.ActivityLotResponse{}
	var err error
	alots, err := p.accountsStorage.GetActivityLotsForAccount(uid, accountId)
	for _, lot := range alots {
		if strings.Compare(lot.Symbol, symbol) != 0 {
			continue
		}
		if lot.Status != domain.LotStatusOpen {
			continue
		}
		nlot := dto.NewActivityLotResponseFromActivityLot(*lot)
		lots = append(lots, nlot)
	}
	return lots, err
}

func (p PortfolioService) GetActivities(uid string, category string, atype string,
	acctIds []string, startDate time.Time, endDate time.Time) ([]dto.ActivityResponse, error) {

	ractvs := []dto.ActivityResponse{}

	acctIdsm := make(map[string]string)
	for _, acctId := range acctIds {
		acctIdsm[acctId] = acctId
	}

	accts, err := p.accountsStorage.GetAccounts(uid)
	if err != nil {
		return ractvs, nil
	}
	acctsm := make(map[string]*domain.Account)
	for _, acct := range accts {
		if len(acctIdsm) > 0 {
			if _, ok := acctIdsm[acct.ID]; !ok {
				continue
			}
		}
		acctsm[acct.ID] = acct
	}

	actvs, err := p.accountsStorage.GetActivities(uid)
	if err != nil {
		return nil, err
	}

	var filter bool
	for _, actv := range actvs {

		acct := acctsm[actv.AccountID]
		if acct == nil {
			// p.logger.Error("GetHoldings - Account not found", "AccountId", actv.AccountID, "AcvitityId", actv.ID)
			// log.Println(lot)
			continue
		}
		p.logger.Debug("GetActivities", "Actv", actv.Debug(), "Date", actv.GlAmount)

		filter = utils.IsDateBetween(startDate, endDate, actv.Date)
		if !filter {
			continue
		}
		// filter = filterAccount(acctIdsm, acct, category, atype, acctIds)
		filter = core.FilterAccount(acctIdsm, acct)
		if !filter {
			continue
		}
		ractv := dto.NewActivityResponseFromActivity(*acct, *actv)
		ractv.Value = actv.Value
		ractv.GlAmount = actv.GlAmount
		ractv.RcvAccount = actv.RcvAccountID
		ractv.SentAccount = actv.SentAccountID
		ractv.RcvBalance = actv.RcvBalance
		ractv.SentBalance = actv.SentBalance
		if actv.TxnType == domain.ActivityTypeDividend || actv.TxnType == domain.ActivityTypeInterest {
			ractv.Notes = fmt.Sprintf("For %s", actv.SentSymbol)
		}

		acct = acctsm[actv.RcvAccountID]
		if acct != nil {
			ractv.RcvAccount = acct.ID
		}
		acct = acctsm[actv.SentAccountID]
		if acct != nil {
			ractv.SentAccount = acct.ID
		}

		// if actv.Orphan {
		// 	log.Println(actv.ID)
		// }
		ractvs = append(ractvs, ractv)
	}

	p.logger.Info("GetActivities", "Actvs", len(ractvs))

	return ractvs, nil
}

func (p PortfolioService) GetIncome(uid string, category string, atype string,
	acctIds []string, startDate time.Time, endDate time.Time) ([]dto.IncomeResponse, error) {

	acctIdsm := make(map[string]string)
	for _, acctId := range acctIds {
		acctIdsm[acctId] = acctId
	}

	accts, err := p.accountsStorage.GetAccounts(uid)
	if err != nil {
		return nil, fmt.Errorf("accounts not found")
	}
	acctsm := make(map[string]*domain.Account)
	for _, acct := range accts {
		acctsm[acct.ID] = acct
	}

	actvs, err := p.accountsStorage.GetActivities(uid)
	if err != nil {
		return nil, fmt.Errorf("activites error")
	}
	var filter bool
	incomes := []dto.IncomeResponse{}
	incomerm := map[string]*dto.IncomeResponse{}

	for _, actv := range actvs {

		if !actv.IsIncome() {
			continue
		}

		acct := acctsm[actv.RcvAccountID]
		if acct == nil {
			p.logger.Error("GetHoldings - Account not found", "AccountId", actv.AccountID, "AcvitityId", actv.ID)
			// log.Println(lot)
			continue
		}

		filter = utils.IsDateBetween(startDate, endDate, actv.Date)
		if !filter {
			continue
		}
		// filter = filterAccount(acctIdsm, acct, category, atype, acctIds)
		filter = core.FilterAccount(acctIdsm, acct)
		if !filter {
			continue
		}

		var amount decimal.Decimal
		var symbol string

		// 1. Determine amount and symbol directly from activity data
		if actv.TxnType == domain.ActivityTypeDividend || actv.TxnType == domain.ActivityTypeInterest {
			symbol = actv.SentSymbol
			amount = actv.RcvAmount
		} else {
			symbol = actv.RcvSymbol
			amount = actv.SentAmount
		}

		category := string(acct.Category)
		accType := string(acct.Type)
		blockchain := acct.Blockchain()
		year := actv.Date.Year()
		month := actv.Date.Month()

		// 2. Build the unique map key
		key := fmt.Sprintf("%s-%s-%s-%s-%s-%d", category, accType, blockchain, acct.ID, symbol, year)

		// 3. Fetch or instantiate the pointer record
		nincome := incomerm[key]
		if nincome == nil {
			nincome = &dto.IncomeResponse{
				Category:   category,
				Type:       accType,
				Blockchain: blockchain,
				AccountId:  acct.ID,
				Year:       year,
				Symbol:     symbol,
				Values:     make([]decimal.Decimal, 12),
			}
			incomerm[key] = nincome
			incomes = append(incomes, *nincome)
		}

		nincome.Values[month-1] = nincome.Values[month-1].Add(amount)
	}
	return incomes, nil
}

func (p PortfolioService) GetGLEntries(uid string, accountIds []string, startDate time.Time, endDate time.Time) ([]*domain.GLEntry, error) {
	return p.accountsStorage.GetGlEntries(uid, accountIds, startDate, endDate)
}

func (p PortfolioService) RefreshUserAccounts(ctx context.Context, uid string, simulate bool) error {
	p.logger.Info("RefreshUserAccounts", "UID", uid)
	portfolio := portfolio.NewPortfolio(
		p.userStorage, p.accountsStorage, p.tickersService.storage,
		p.providerStorage,
		p.cryptoStorage,
		p.encryptionService,
		p.syncRegistry,
		p.transformerRegistry,
		p.logger,
	)
	return portfolio.RefreshUserAccounts(ctx, uid, simulate)
}
func (p PortfolioService) SyncUserAccounts(ctx context.Context, uid string) error {
	p.logger.Trace("SyncUserAccounts", "UID", uid)
	portfolio := portfolio.NewPortfolio(
		p.userStorage,
		p.accountsStorage, p.tickersService.storage,
		p.providerStorage,
		p.cryptoStorage,
		p.encryptionService,
		p.syncRegistry,
		p.transformerRegistry,
		p.logger,
	)
	return portfolio.SyncUserAccounts(ctx, uid)
}
