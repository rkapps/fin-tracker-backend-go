package dto

import (
	"time"

	"github.com/rkapps/fin-tracker-backend-go/internal/domain"
	"github.com/shopspring/decimal"
)

type ActivityLotResponse struct {
	AccountID string `json:"acctId"  bson:"accountId"`
	// traceability
	ActivityID      string `json:"actvId"       bson:"actvId"`      // acquisition activity
	ActivityTxnType string `json:"actvTxnType"  bson:"actvTxnType"` // acquisition activity

	// asset
	Symbol string     `json:"symbol"  bson:"symbol"`
	Date   *time.Time `json:"date"    bson:"date"` // acquisition date
	// quantity tracking
	Amount decimal.Decimal `json:"qty"     bson:"Amount"` // remaining quantity
	// cost basis
	Cost      decimal.Decimal `json:"cost"      bson:"cost"`      // cost per unit
	CostValue decimal.Decimal `json:"costValue" bson:"costValue"` // Cost * OrigQty

	OrigDate      *time.Time      `json:"origDate"    bson:"origDate"`  // acquisition date
	OrigAmount    decimal.Decimal `json:"origAmount" bson:"origAmount"` // quantity at creation
	OrigAccountId string          `json:"origAccountId"  bson:"origAccountId"`

	// lifecycle
	Status domain.LotStatus `json:"status" bson:"status"`
}

func NewActivityLotResponseFromActivityLot(clot domain.ActivityLot) ActivityLotResponse {
	lot := ActivityLotResponse{}
	lot.AccountID = clot.AccountID
	lot.ActivityID = clot.ActivityID
	lot.ActivityTxnType = clot.ActivityTxnType
	lot.Amount = clot.Amount
	lot.Cost = clot.Cost
	lot.CostValue = clot.CostValue
	lot.Date = clot.Date
	lot.OrigDate = clot.OrigDate
	lot.OrigAccountId = clot.OrigAccountId
	lot.OrigAmount = clot.OrigAmount
	lot.Status = clot.Status
	return lot
}
