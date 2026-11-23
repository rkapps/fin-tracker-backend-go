package solana

import (
	"os"
	"testing"

	"github.com/rkapps/fin-tracker-backend-go/cmd/common/logger"
)

func TestEpochInfo(t *testing.T) {

	logConfig := logger.New()
	apiKey := os.Getenv("SOLANA_ALCHEMY_API_KEY")
	if apiKey == "" {
		t.Skip("SOLANA_ALCHEMY_API_KEY not set")
	}

	provider := New(NewAlchemyHTTPClient(apiKey), logConfig)
	result, err := provider.HTTP.GetSolanaEpochInfo()
	if err != nil {
		t.Fatalf("GetSolanaEpochInfo error: %v", err)
	}
	t.Logf("epoch info: %+v", result)
}

func TestInflationReward(t *testing.T) {

	logConfig := logger.New()
	apiKey := os.Getenv("SOLANA_ALCHEMY_API_KEY")
	if apiKey == "" {
		t.Skip("SOLANA_ALCHEMY_API_KEY not set")
	}

	provider := New(NewAlchemyHTTPClient(apiKey), logConfig)
	result, err := provider.HTTP.GetSolanaInflationReward(1040, []string{"DmRguNw2DZRaqntMGxxFqGVUzp18mMkBfCaM5M1Chef4"})
	if err != nil {
		t.Fatalf("GetSolanaEpochInfo error: %v", err)
	}
	t.Logf("epoch info: %+v", result)
}
