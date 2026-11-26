package gl

import (
	"fmt"
	"log"

	"github.com/rkapps/fin-tracker-backend-go/cmd/common/logger"
	"github.com/rkapps/fin-tracker-backend-go/internal/domain"
	"github.com/rkapps/fin-tracker-backend-go/internal/gl/processor"
)

func ResolveProcessor(actv domain.Activity, lm processor.LotManager, logger *logger.Logger) (processor.ActivityProcessor, error) {

	switch actv.TxnType {

	// rollover, deposit and withdraw
	case domain.ActivityTypeRollover, domain.ActivityTypeDeposit, domain.ActivityTypeWithdraw:
		return processor.NewCashActivityProcessor(logger), nil

	// buy
	case domain.ActivityTypeBuy:
		return processor.NewAcquisitionActivityProcessor(logger), nil

	// receive
	case domain.ActivityTypeReceive:
		return processor.NewReceiveActivityProcessor(logger), nil

	// sell
	case domain.ActivityTypeSell:
		return processor.NewDisposalActivityProcessor(logger), nil

	// send
	case domain.ActivityTypeSend:
		return processor.NewSendActivityProcessor(logger), nil

	// fee
	case domain.ActivityTypeFee:
		return processor.NewFeeActivityProcessor(logger), nil

	// adjustment
	case domain.ActivityTypeAdjustment:
		return processor.NewAdjustmentActivityProcessor(logger), nil

	// transfer
	case domain.ActivityTypeTransfer:
		return processor.NewTransferActivityProcessor(logger), nil

	// trade (currency-stablecoin)
	case domain.ActivityTypeTrade:
		return processor.NewTradeActivityProcessor(logger), nil

	// stock dividends, income and interest
	case domain.ActivityTypeDividend, domain.ActivityTypeIncome, domain.ActivityTypeInterest:
		return processor.NewIncomeActivityProcessor(logger), nil

	// rewards, rebates and airdrops
	case domain.ActivityTypeReward, domain.ActivityTypeRebate, domain.ActivityTypeAirdrop:
		return processor.NewRewardActivityProcessor(logger), nil

	// delegations on cardano, solana. used to reduce fee
	case domain.ActivityTypeDelegation:
		return processor.NewDelegationActivityProcessor(logger), nil

	// stake and unstake - nothing really happens
	case domain.ActivityTypeStake, domain.ActivityTypeUnStake:
		return processor.NewFeeActivityProcessor(logger), nil

	// addliquidity - dispose the sent, , stakefee
	case domain.ActivityTypeTradeIn, domain.ActivityTypeAddLiquidity, domain.ActivityTypeStakeFee:
		return processor.NewTradeInActivityProcessor(logger), nil

	// exitliquidity - add the receive
	case domain.ActivityTypeTradeOut, domain.ActivityTypeExitLiquidity:
		return processor.NewTradeOutActivityProcessor(logger), nil

	// lost
	case domain.ActivityTypeLost:
		return processor.NewLostActivityProcessor(logger), nil

	}

	log.Printf("ResolveProcess: %v", actv)
	return nil, fmt.Errorf("'%s' activity processor not available.", actv.TxnType)
}
