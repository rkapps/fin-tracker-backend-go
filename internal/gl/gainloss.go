package gl

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rkapps/fin-tracker-backend-go/cmd/common/logger"
	"github.com/rkapps/fin-tracker-backend-go/internal/core"
	"github.com/rkapps/fin-tracker-backend-go/internal/domain"
	"github.com/rkapps/fin-tracker-backend-go/internal/gl/processor"
	"github.com/rkapps/fin-tracker-backend-go/internal/utils"
	"github.com/shopspring/decimal"
)

const (
	MAX_DECIMALS = 8
)

// GainLoss implements processor.LotManager
var _ processor.LotManager = (*GainLoss)(nil) // compile time check

// GainLossService is the interface for running gain/loss computation.
type GainLossService interface {
	Run(ctx context.Context, accts []domain.Account, actvs []domain.Activity) (GainLossResult, error)
}

// GainLoss owns all state for a single GL run.
// Created fresh per user per run — never reused.
type GainLoss struct {
	user            domain.User
	acctsm          map[string]domain.Account
	acctLotSeqMap   map[string]int // lot seq counter per account
	costBasisMethod domain.CostBasisMethod
	GLEntries       []*domain.GLEntry
	// logConfig          *logger.Config
	logger             *logger.Logger
	lotsMap            map[string][]*domain.ActivityLot // keyed by accountID
	simulate           bool
	transferActivities map[string]*domain.Activity      // keyed by activityID
	transferLots       map[string][]*domain.ActivityLot // keyed by activityID
	transferOrder      []string                         // activity ids, in the order the sends were processed
	debug              bool
}

// GainLossResult is the output of one GL run.
type GainLossResult struct {
	Actvs     []*domain.Activity
	GLEntries []*domain.GLEntry
	Lots      []*domain.ActivityLot
}

// NewGainLoss creates a fresh GainLoss for one run.
func NewGainLoss(user domain.User, accts []*domain.Account, simulate bool, logger *logger.Logger) *GainLoss {

	plog := logger.Child("gainloss")

	acctsm := make(map[string]domain.Account)
	for _, acct := range accts {
		acctsm[acct.ID] = *acct
	}

	return &GainLoss{
		acctsm:        acctsm,
		acctLotSeqMap: make(map[string]int),
		lotsMap:       make(map[string][]*domain.ActivityLot),
		logger:        plog,
		// logConfig:          logConfig,
		simulate:           simulate,
		transferActivities: make(map[string]*domain.Activity),
		transferLots:       make(map[string][]*domain.ActivityLot),
	}
}

// Run processes all activities and produces lots and GL entries.
func (gl *GainLoss) Run(ctx context.Context, actvs []*domain.Activity) (GainLossResult, error) {

	newctx := logger.WithContext(context.Background(), gl.logger)

	gl.logger.Debug("---Run---", "CostBasisMethod", gl.costBasisMethod)
	// TODO: sort activities chronologically before processing
	// TODO: range over activities
	//       resolve processor by activity type
	//       call processor.Process(ctx, activity, gl)
	//       accumulate lots and GL entries
	gr := &GainLossResult{}
	uactvs := []*domain.Activity{}

	// sort activities
	slices.SortFunc(actvs, func(a, b *domain.Activity) int {
		if c := a.Date.Compare(b.Date); c != 0 {
			return c
		}
		if c := cmp.Compare(txnRank(a.TxnType), txnRank(b.TxnType)); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})

	for i, actv := range actvs {
		if i > 650 {
			// break
		}

		gl.debug = false
		if //strings.Compare(actv.AccountID, "Solana-Fa8jM") == 0 ||
		strings.Compare(actv.ID, "LMVM2U-BBPIO-HLXSON") == 0 {
			// gl.debug = true
		}
		if gl.debug {
			gl.logger.Info("---Run---")
			gl.logger.Info("---Run---", "Activity", actv.ID)
			gl.logger.Info("---Run---", "Activity", actv.Debug(), "Date", actv.Date)
			gl.logger.Info("---Run---", "RcvAccount", actv.RcvAccountID, "Amount", fmt.Sprintf("%s-%v", actv.RcvSymbol, actv.RcvAmount))
			gl.logger.Info("---Run---", "SentAccount", actv.SentAccountID, "Amount", fmt.Sprintf("%s-%v", actv.SentSymbol, actv.SentAmount))
		}
		if actv.TxnType == domain.ActivityTypeIgnore {
			continue
		}

		processor, err := ResolveProcessor(*actv, gl, gl.logger)
		if err != nil {
			// gl.logger.Error()
			gl.logger.Error("Run", "Error", err)
			continue
		}
		pr, err := processor.Process(newctx, actv, gl)
		if err != nil {
			gl.logger.Error("Run", "Error", err)
			continue
		}

		//set orphan to false
		actv.Orphan = false
		// update activity
		actv.Value = pr.Value
		if gl.debug {
			gl.logger.Info("---Run---", "Value", actv.Value)
		}
		// log.Printf("Account: %s Fee: %s-%v", actv.RcvAccountID, actv.FeeCurrency, actv.Fee)
		// gl.UpdateCashLot(ctx, actv, actv.AccountID, actv.FeeCurrency, actv.Fee)

		gl.logger.Trace("RUn", "Lots", len(gl.lotsMap))
		actv.RcvBalance = gl.getOpenBalance(actv.RcvAccountID, actv.RcvSymbol)
		actv.SentBalance = gl.getOpenBalance(actv.SentAccountID, actv.SentSymbol)
		if gl.debug {
			gl.logger.Info("Run", "RcvBalance", fmt.Sprintf("%s %v", actv.RcvSymbol, actv.RcvBalance))
			gl.logger.Info("Run", "SentBalance", fmt.Sprintf("%s  %v", actv.SentSymbol, actv.SentBalance))
			gl.logger.Info("Run", "Result", len(pr.Lots))
		}

		uactvs = append(uactvs, actv)
	}

	for _, actv := range gl.transferActivities {
		actv.Orphan = true
		if //strings.Compare(actv.AccountID, "Solana-Fa8jM") == 0 ||
		strings.Compare(actv.ID, "b26a89dd422bc98af78b6c5cc114fc67d3733ee9") == 0 {
			// gl.logger.Info("---Run---", "Activity", actv.Debug(), "orphan", actv.Orphan)
		}
	}
	gr.Actvs = uactvs
	gr.GLEntries = gl.GLEntries
	gr.Lots = utils.FlattenMap(gl.lotsMap)
	gl.logger.Info("Run", "UpdatedActivities", len(gr.Actvs))

	return *gr, nil
}

// lot creation
func (gl *GainLoss) CreateAssetLot(ctx context.Context, actv *domain.Activity, acctId string, symbol string, qty decimal.Decimal, value decimal.Decimal) *domain.ActivityLot {

	logger := logger.FromContext(ctx) // ← gets processor's logger

	nlot := domain.NewLotFromActivity(*actv)
	nlot.AccountID = acctId
	nlot.LotSeq = gl.NextLotSeq(ctx, nlot.AccountID)
	nlot.ID = fmt.Sprintf("%s-%d", nlot.AccountID, nlot.LotSeq)
	nlot.Symbol = symbol
	nlot.Amount = qty.Round(MAX_DECIMALS)
	nlot.CostValue = value
	if !nlot.Amount.IsZero() {
		nlot.Cost = nlot.CostValue.Div(nlot.Amount).Round(MAX_DECIMALS)
	}
	nlot.CostValue = nlot.CostValue.Round(MAX_DECIMALS)

	key := getAccountSymbolKey(nlot.AccountID, symbol)
	lots := gl.lotsMap[key]
	if len(lots) == 0 {
		lots = []*domain.ActivityLot{}
	}
	lots = append(lots, nlot)
	gl.lotsMap[key] = lots
	logger.Debug("CreateAssetLot", "Asset", fmt.Sprintf("%s Qty: %v-%v", nlot.Symbol, nlot.Amount, nlot.CostValue))

	return nlot
}

func (gl *GainLoss) CloseLot(ctx context.Context, lot *domain.ActivityLot) error {
	return nil
}

func (gl *GainLoss) CreateGLDisposal(ctx context.Context, lots []*domain.ActivityLot, activity *domain.Activity, price decimal.Decimal) decimal.Decimal {

	logger := logger.FromContext(ctx) // ← gets processor's logger

	tgainLoss := decimal.Zero
	acct := gl.acctsm[activity.AccountID]
	if gl.debug {
		logger.Info("CreateGLDisposal", "Amount", fmt.Sprintf("%v--%v", activity.RcvAmount, activity.SentAmount))
	}

	// price := activity.RcvAmount.Div(activity.SentAmount)

	for _, lot := range lots {
		proceeds := lot.Amount.Mul(price).Round(MAX_DECIMALS)
		gainLoss := proceeds.Sub(lot.CostValue)
		tgainLoss = tgainLoss.Add(gainLoss)

		txgainLoss := decimal.Zero
		if acct.TaxStatus == domain.TaxStatusTaxable {
			txgainLoss = gainLoss
		}

		term := classifyTerm(*lot.Date, activity.Date)

		detail := &domain.GLDisposalDetail{
			CostBasis:        lot.CostValue,
			CostBasisPerUnit: lot.Cost,
			Proceeds:         proceeds,
			ProceedsPerUnit:  price,
			GainLoss:         gainLoss,
			TaxableGainLoss:  txgainLoss,
			Term:             term,
			AcquiredDate:     *lot.Date,
		}

		glEntry := &domain.GLEntry{
			ID:         glEntryID(activity.ID, lot.ID, "disposal"),
			UID:        lot.UID,
			AccountID:  lot.AccountID,
			ActivityID: activity.ID,
			LotID:      lot.ID,
			TxnType:    activity.TxnType,
			GLType:     domain.GLTypeDisposal,
			Symbol:     lot.Symbol,
			Quantity:   lot.Amount,
			Detail:     detail,
			TaxDate:    activity.Date,
		}
		gl.GLEntries = append(gl.GLEntries, glEntry)
		if gl.debug {
			logger.Info("CreateGlDisposal", "Lot", fmt.Sprintf("Qty: %v CostValue: %v Proceeds: %v", lot.Amount, lot.CostValue, proceeds), "gainloss", gainLoss)
		}
	}
	if gl.debug {
		logger.Info("CreateGlDisposal", "tgainloss", tgainLoss)
	}

	return tgainLoss
}
func (gl *GainLoss) CreateGLIncome(ctx context.Context, lot *domain.ActivityLot, activity *domain.Activity) error {

	logger := logger.FromContext(ctx) // ← gets processor's logger
	acct := gl.acctsm[activity.AccountID]

	txgainLoss := decimal.Zero
	gainLoss := activity.RcvAmount
	if acct.TaxStatus == domain.TaxStatusTaxable {
		txgainLoss = gainLoss
	}
	detail := &domain.GLIncomeDetail{
		Income:        gainLoss,
		TaxableIncome: txgainLoss,
		ReceivedDate:  activity.Date,
	}

	glEntry := &domain.GLEntry{
		ID:         glEntryID(activity.ID, lot.ID, "income"),
		UID:        lot.UID,
		AccountID:  lot.AccountID,
		ActivityID: activity.ID,
		LotID:      lot.ID,
		TxnType:    activity.TxnType,
		GLType:     domain.GLTypeIncome,
		Symbol:     activity.RcvSymbol,
		Quantity:   gainLoss,
		Detail:     detail,
		TaxDate:    activity.Date,
	}
	gl.GLEntries = append(gl.GLEntries, glEntry)
	logger.Debug("CreateGlIncome", "gainloss", gainLoss)
	return nil
}

// lot querying
func (gl *GainLoss) GetOpenLots(ctx context.Context, acct domain.Account, symbol string) []*domain.ActivityLot {

	var lots []*domain.ActivityLot
	var ulots []*domain.ActivityLot

	if len(acct.ID) > 0 {
		key := getAccountSymbolKey(acct.ID, symbol)

		lots = gl.lotsMap[key]
		for _, lot := range lots {
			if strings.Compare(string(lot.Status), string(domain.LotStatusOpen)) == 0 {
				ulots = append(ulots, lot)
			}
		}
	}

	return ulots
}

// MatchOpenLots returns lots in the correct order for disposal.
// Method is resolved per account — crypto uses HIFO, securities use FIFO.
func (gl *GainLoss) MatchOpenLots(ctx context.Context, account domain.Account, symbol string) []*domain.ActivityLot {

	logger := logger.FromContext(ctx) // ← gets processor's logger

	method := gl.resolveLotMatchingMethod(account)
	lots := gl.GetOpenLots(ctx, account, symbol)

	logger.Debug("MatchLots", "method", method, "openLots", len(lots))
	gl.sortLots(method, lots) // ← no return needed
	return lots
}

func (gl *GainLoss) MatchTransfer(ctx context.Context, actv *domain.Activity) ([]*domain.ActivityLot, *domain.Activity, bool) {

	logger := logger.FromContext(ctx) // ← gets processor's logger

	// for id, sentActv := range gl.transferActivities {
	for _, id := range gl.transferOrder { // oldest send first
		sentActv, ok := gl.transferActivities[id]
		if !ok {
			continue // already matched
		}
		if gl.debug {
			// if gl.matchTransfer(sentActv, actv) {
			logger.Debug("MatchLots", "id", id, "sactv", sentActv.RcvAccount, "ractv", actv.AccountID)
			logger.Debug("MatchLots", "sentSymbol", sentActv.SentSymbol, "rcvSymbol", actv.RcvSymbol)
			logger.Debug("MatchLots", "sentAmount", sentActv.SentAmount, "rcvAmount", actv.RcvAmount)
		}

		matches := false
		// this matches the id from the import
		if (sentActv.RcvAccount == actv.AccountID && sentActv.SentSymbol == actv.RcvSymbol) ||
			(sentActv.SentSymbol == actv.RcvSymbol && core.AmountsMatch(sentActv.SentAmount, actv.RcvAmount)) {
			matches = true
		}

		// polygon eth-weth
		if sentActv.SentSymbol == "ETH" && actv.RcvSymbol == "WETH" && core.AmountsMatch(sentActv.SentAmount, actv.RcvAmount) {
			matches = true
		}

		// polygon usdc- usdc.e
		if sentActv.SentSymbol == "USDC.e" && actv.RcvSymbol == "USDC" && core.AmountsMatch(sentActv.SentAmount, actv.RcvAmount) {
			matches = true
		}
		// polygon eth-weth
		if sentActv.SentSymbol == "USDC" && actv.RcvSymbol == "USDC.e" && core.AmountsMatch(sentActv.SentAmount, actv.RcvAmount) {
			matches = true
		}

		// polygon matic-pol
		if sentActv.SentSymbol == "MATIC" && actv.RcvSymbol == "POL" && core.AmountsMatch(sentActv.SentAmount, actv.RcvAmount) {
			matches = true
		}

		if !matches {
			continue
		}

		lots := gl.transferLots[id]
		if gl.debug {
			logger.Info("MatchLots", "lots", lots)
		}
		delete(gl.transferLots, id)
		delete(gl.transferActivities, id)
		return lots, sentActv, true

	}
	return nil, nil, false
}

// seq management
func (gl *GainLoss) NextLotSeq(ctx context.Context, accountID string) int {
	gl.acctLotSeqMap[accountID]++
	return gl.acctLotSeqMap[accountID]
}

// lot consumption
func (gl *GainLoss) ReduceLotQty(ctx context.Context, actv *domain.Activity, samount decimal.Decimal) ([]*domain.ActivityLot, decimal.Decimal, error) {

	logger := logger.FromContext(ctx) // ← gets processor's logger
	tvalue := decimal.Zero
	touched := make([]*domain.ActivityLot, 0)

	acct := gl.acctsm[actv.AccountID]
	if len(acct.ID) == 0 {
		return touched, tvalue, fmt.Errorf("account does not exist for %s", actv.AccountID)
	}
	if gl.debug {
		logger.Info("ReduceLotQty", "Account", actv.AccountID)
		logger.Info("ReduceLotQty", "Symbol", fmt.Sprintf("%s-%v", actv.SentSymbol, samount))
		key := getAccountSymbolKey(acct.ID, actv.SentSymbol)
		alots := gl.lotsMap[key]
		logger.Info("ReduceLotQty", "key", key, "lots", len(alots))
		for _, lot := range alots {
			logger.Debug("ReduceLotQty", "lot", lot.Debug())
		}
	}

	lots := gl.MatchOpenLots(ctx, acct, actv.SentSymbol)
	if gl.debug {
		logger.Debug("ReduceLotQty", "Lots", len(lots))
	}

	// set total qty
	tqty := decimal.Zero
	aqty := samount
	if gl.debug {
		for _, lot := range lots {
			logger.Debug("ReduceLotQty-000", "lot", lot.Debug())
		}
	}

	for _, lot := range lots {
		if gl.debug {
			logger.Debug("ReduceLotQty-1", "lot", lot.Debug())
		}
		cqty := lot.Amount
		if tqty.Add(cqty).GreaterThan(aqty) {
			dtqty := tqty
			dtqty = dtqty.Add(cqty).Sub(aqty)
			cqty = cqty.Sub(dtqty)
		}

		// snapshot the consumed qty before reducing
		touchedLot := domain.ActivityLot{}
		touchedLot.UID = lot.UID
		touchedLot.AccountID = lot.AccountID
		touchedLot.ActivityID = lot.ActivityID
		touchedLot.ActivityTxnType = lot.ActivityTxnType
		touchedLot.ID = lot.ID
		touchedLot.Date = lot.Date
		touchedLot.Symbol = lot.Symbol
		touchedLot.Amount = cqty.Round(MAX_DECIMALS)
		touchedLot.Cost = lot.Cost
		touchedLot.CostValue = cqty.Mul(lot.Cost).Round(MAX_DECIMALS)
		touchedLot.OrigDate = lot.OrigDate
		touchedLot.OrigAccountId = lot.OrigAccountId
		touchedLot.OrigAmount = lot.OrigAmount
		tvalue = tvalue.Add(touchedLot.CostValue)

		logger.Trace("ConsumeQty", "cqty", cqty)
		// reduce lot qty
		lot.Amount = lot.Amount.Sub(cqty)
		lot.CostValue = lot.Amount.Mul(lot.Cost)

		if gl.debug {
			logger.Debug("ReduceLotQty", "Amount", lot.Amount)
		}
		// close the lot if zero
		if lot.Amount.IsZero() {
			lot.Status = domain.LotStatusClosed
		}

		// sum up the total quantity and value
		tqty = tqty.Add(cqty)
		if gl.debug {
			logger.Debug("Touched", "lot", touchedLot.Debug())
			logger.Debug("ReduceLotQty-2", "lot", lot.Debug())
			logger.Trace("ConsumeQty", "tqty", tqty)
		}
		touched = append(touched, &touchedLot)

		if tqty.GreaterThanOrEqual(aqty) {
			break
		}
	}

	if gl.debug {
		for _, lot := range lots {
			logger.Debug("ReduceLotQty-555", "lot", lot.Debug())
		}
	}

	return touched, tvalue, nil
}

func (gl *GainLoss) StoreTransfer(ctx context.Context, actv *domain.Activity, lots []*domain.ActivityLot) {

	logger := logger.FromContext(ctx) // ← gets processor's logger
	logger.Debug("StoreTransfer", "lots", lots)

	gl.transferActivities[actv.ID] = actv
	gl.transferLots[actv.ID] = lots
	gl.transferOrder = append(gl.transferOrder, actv.ID)
}

// UpdateCashLot always SUBTRACTS amount from the cash lot's Amount and
// CostValue. Callers are responsible for sign:
//   - money LEAVING this cash balance (a buy funded from cash, a withdrawal)
//     → pass a POSITIVE amount
//   - money ENTERING this cash balance (a deposit, a sell landing in cash)
//     → pass a NEGATIVE amount
func (gl GainLoss) UpdateCashLot(ctx context.Context, actv *domain.Activity, acctId string, symbol string, amount decimal.Decimal) (*domain.ActivityLot, error) {

	logger := logger.FromContext(ctx) // ← gets processor's logger

	var lot *domain.ActivityLot
	key := getAccountSymbolKey(acctId, symbol)
	lots := gl.lotsMap[key]

	if len(lots) == 0 {
		lot = gl.CreateAssetLot(ctx, actv, acctId, symbol, decimal.Zero, decimal.Zero)
		lots = []*domain.ActivityLot{}
		lots = append(lots, lot)
		gl.lotsMap[key] = lots
	}

	lot = lots[0]
	if gl.debug {
		logger.Info("UpdateCashLot", "Key", key, "lot", lot.Debug())
	}

	logger.Debug("UpdateCashLot", "Deposit Qty", fmt.Sprintf("%s-%v", symbol, amount))
	lot.Amount = lot.Amount.Sub(amount)
	lot.CostValue = lot.CostValue.Sub(amount)
	logger.Debug("UpdateCashLot", "Prev Qty", fmt.Sprintf("%v", lot.CostValue))

	if lot.Amount.IsZero() {
		lot.Cost = decimal.Zero
	} else {
		lot.Cost = lot.CostValue.Div(lot.Amount)
	}
	lot.Cost = lot.Cost.Round(MAX_DECIMALS)

	return lot, nil
}

func (gl GainLoss) UpdateFeeLot(ctx context.Context, actv *domain.Activity) decimal.Decimal {

	value := decimal.Zero
	// logger := logger.FromContext(ctx) // ← gets processor's logger
	if strings.Compare(actv.FeeCurrency, "USD") == 0 {

		// switch actv.TxnType {
		// case domain.ActivityTypeWithdraw, domain.ActivityTypeSell:
		// 	log.Println(actv.Fee)
		// 	gl.UpdateCashLot(ctx, actv, actv.AccountID, actv.FeeCurrency, actv.Fee.Neg())
		// // case domain.ActivityTypeDeposit, domain.ActivityTypeBuy:
		// default:
		gl.UpdateCashLot(ctx, actv, actv.AccountID, actv.FeeCurrency, actv.Fee)

		// }

		value = actv.Fee
	} else {
		_, value, _ = gl.ReduceLotQty(ctx, actv, actv.Fee)
	}
	return value
}

// resolveLotMatchingMethod returns the correct method for an account.
// Account level overrides user preference. Falls back to category default.
func (gl *GainLoss) resolveLotMatchingMethod(account domain.Account) domain.CostBasisMethod {
	// account level override — user explicitly set it
	if account.CostBasisMethod != "" {
		return account.CostBasisMethod
	}

	// user global preference
	if gl.costBasisMethod != "" {
		return gl.costBasisMethod
	}

	// category default
	return defaultLotMatchingMethod(account.Category)
}

func (gl *GainLoss) getOpenBalance(acctId string, symbol string) decimal.Decimal {

	balance := decimal.Zero
	key := getAccountSymbolKey(acctId, symbol)
	lots := gl.lotsMap[key]
	if gl.debug {
		gl.logger.Debug("getOpenBalance", "Key", key, "Lots", len(lots))
	}

	for _, lot := range lots {
		if gl.debug {
			gl.logger.Debug("getOpenBalance", "lot", lot.Debug())
		}
		if lot.Status == domain.LotStatusOpen {
			balance = balance.Add(lot.Amount)
		}
	}

	return balance
}

func (gl *GainLoss) sortLots(method domain.CostBasisMethod, lots []*domain.ActivityLot) {
	switch method {
	case domain.CostBasisHIFO:

		sort.SliceStable(lots, func(i, j int) bool {
			return lots[i].Cost.GreaterThan(lots[j].Cost)
		})
	default:
		sort.SliceStable(lots, func(i, j int) bool {
			return lots[i].Date.Before(*lots[j].Date)
		})
	}
}

// get account and symbol key
func getAccountSymbolKey(account, currency string) string {
	return fmt.Sprintf("%s:%s", account, currency)
}

// defaultLotMatchingMethod returns the default method for an account category.
func defaultLotMatchingMethod(category domain.AccountCategory) domain.CostBasisMethod {
	switch category {
	case domain.CategoryCrypto:
		return domain.CostBasisHIFO
	default:
		return domain.CostBasisFIFO
	}
}

func classifyTerm(acquired, disposed time.Time) domain.TaxTerm {
	oneYearLater := acquired.AddDate(1, 0, 0)
	if disposed.After(oneYearLater) {
		return domain.TermLong
	}
	return domain.TermShort
}

func txnRank(t domain.ActivityType) int {
	switch strings.ToLower(string(t)) {
	case "transfer":
		return 0
	case "deposit", "rollover", "buy", "dividend", "income", "interest", "reward", "rebate",
		"airdrop", "adjustment", "exitliquidity", "tradeout":
		return 1
	case "send":
		return 2
	case "receive":
		return 3
	case "fee", "stakefee", "stake", "unstake", "delegation":
		return 5 // fees and staking bookkeeping come after the main action in the same second
	default: // sell, trade, tradein, addliquidity, withdraw, lost, ...
		return 4
	}
}

var glNamespace = uuid.MustParse("6f1d0c3e-2b7a-4c55-9a53-0d1f5a7e8c42") // any fixed UUID, defined once

func glEntryID(activityID, lotID, kind string) string {
	return uuid.NewSHA1(glNamespace, []byte(activityID+"|"+lotID+"|"+kind)).String()
}
