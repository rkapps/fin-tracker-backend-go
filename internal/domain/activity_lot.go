package domain

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

type ActivityLot struct {
	ID        string `json:"id"      bson:"_id"`
	UID       string `json:"-"       bson:"uid"`
	AccountID string `json:"acctId"  bson:"accountId"`

	// traceability
	ActivityID      string `json:"actvId"       bson:"actvId"`      // acquisition activity
	ActivityTxnType string `json:"actvTxnType"  bson:"actvTxnType"` // acquisition activity
	// SellActivityID string `json:"sellActvId"   bson:"sellActvId"` // disposal activity
	LotSeq int `json:"lotSeq"       bson:"lotSeq"` // FIFO ordering

	// asset
	Symbol string     `json:"symbol"  bson:"symbol"`
	Date   *time.Time `json:"date"    bson:"date"` // acquisition date

	// quantity tracking
	OrigDate      *time.Time      `json:"origDate"    bson:"origDate"`  // acquisition date
	OrigAmount    decimal.Decimal `json:"origAmount" bson:"origAmount"` // quantity at creation
	OrigAccountId string          `json:"origAccountId"  bson:"origAccountId"`
	Amount        decimal.Decimal `json:"qty"     bson:"Amount"` // remaining quantity

	// cost basis
	Cost      decimal.Decimal `json:"cost"      bson:"cost"`      // cost per unit
	CostValue decimal.Decimal `json:"costValue" bson:"costValue"` // Cost * OrigQty

	// lifecycle
	Status LotStatus `json:"status" bson:"status"`
}

// LotStatus tracks the lifecycle of a lot
type LotStatus string

const (
	LotStatusOpen        LotStatus = "open"        // has remaining quantity
	LotStatusClosed      LotStatus = "closed"      // fully consumed by disposal
	LotStatusTransferred LotStatus = "transferred" // moved to another account
)

// Id returns the unique id for the ticker
func (a *ActivityLot) Id() string {
	return a.ID
}

func (a *ActivityLot) CollectionName() string {
	return ACTIVITY_LOT_COLLECTION_NAME
}

func (a *ActivityLot) Debug() string {
	return fmt.Sprintf("%s-%v-%v-%v", a.Symbol, a.Amount, a.Cost, a.CostValue)
}

// NewLotFromActivity creates an ActivityLot from an Activity.
func NewLotFromActivity(activity Activity) *ActivityLot {
	return &ActivityLot{
		UID:             activity.UID,
		AccountID:       activity.AccountID,
		ActivityID:      activity.ID,
		ActivityTxnType: string(activity.TxnType),
		Symbol:          activity.RcvSymbol,
		Date:            &activity.Date,
		OrigDate:        &activity.Date,
		OrigAmount:      activity.RcvAmount,
		OrigAccountId:   activity.AccountID,
		Amount:          activity.RcvAmount,
		Cost:            activity.RcvPrice,
		CostValue:       activity.RcvAmount,
		// Fee:        activity.Fee,
		Status: LotStatusOpen,
	}
}

type CostBasisMethod string

const (
	CostBasisHIFO CostBasisMethod = "hifo"
	CostBasisFIFO CostBasisMethod = "fifo"
	CostBasisLIFO CostBasisMethod = "lifo"
)
