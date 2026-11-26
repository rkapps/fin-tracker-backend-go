package domain

const (

	// Common Fields
	FIELD_UID        = "uid"
	FIELD_ID         = "id"
	FIELD_CODE       = "code"
	FIELD_ACCOUNT_ID = "accountId"
	FIELD_DATE       = "date"
	FIELD_PROVIDER   = "provider"
	FIELD_STREAM     = "stream"
	FIELD_MS         = "ms"

	//Fields
	FIELD_SYMBOL             = "symbol"
	FIELD_EXCHANGE           = "exchange"
	FIELD_ASSET_TYPE         = "asset_type"
	FIELD_NAME               = "name"
	FIELD_SECTOR             = "sector"
	FIELD_INDUSTRY           = "industry"
	FIELD_OVERVIEW           = "overview"
	FIELD_ACTIVE             = "active"
	FIELD_TOTAL_ASSETS       = "total_assets"
	FIELD_YIELD              = "yield"
	FIELD_PRDIFFPERC_SEARCH  = "prDiffPercSearch"
	FIELD_PERFORMANCE_SEARCH = "performanceSearch"
	FIELD_DIFF               = "diff"
	FIELD_PRICE              = "price"
	FIELD_STRATEGIES         = "strategies"
	FIELD_HISTORY_SYMBOL     = "metadata.symbol"
	FIELD_RELEVANCE_SCORE    = "relevance_score"

	// gl entry
	FIELD_GL_ENTRY_TAX_DATE = "taxDate"

	// Fields for transaction
	FIELD_TRANSACTION_GROUP       = "group"
	FIELD_TRANSACTION_CATEGORY    = "category"
	FIELD_TRANSACTION_ACCOUNT     = "account"
	FIELD_TRANSACTION_DESCRIPTION = "description"
	FIELD_TRANSACTION_TAG         = "tag"

	// portfolio Collections
	ACCOUNT_COLLECTION_NAME            = "account"
	ACCOUNT_STATE_COLLECTION_NAME      = "account_state"
	ACCOUNT_CREDENTIAL_COLLECTION_NAME = "account_credential"
	ACCOUNT_SUMMARY_COLLECTION_NAME    = "account_summary"
	ACTIVITY_COLLECTION_NAME           = "activity"
	ACTIVITY_IMPORT_COLLECTION_NAME    = "activity_import"
	ACTIVITY_LOT_COLLECTION_NAME       = "activity_lot"
	ACTIVITY_ADJ_COLLECTION_NAME       = "activity_adj"
	GL_ENTRY_COLLECTION_NAME           = "gl_entry"

	// tickers collection
	TICKER_CONTROL_COLLECTION_NAME   = "ticker_control"
	TICKER_COLLECTION_NAME           = "ticker"
	TICKER_HISTORY_COLLECTION_NAME   = "ticker_history"
	TICKER_INDICATOR_COLLECTION_NAME = "ticker_indicator"
	TICKER_SENTIMENT_COLLECTION_NAME = "ticker_sentiment"
	TICKER_EMBEDDING_COLLECTION_NAME = "ticker_embedding"
	TICKER_NEWS_COLLECTION_NAME      = "ticker_news"
	TICKER_ALPHA_COLLECTION_NAME     = "ticker_alpha"
	TRANSACTION_COLLECTION_NAME      = "transaction"

	// synccursor collection
	SYNC_CURSOR_COLLECTION_NAME  = "sync_cursor"
	RAW_ITEM_COLLECTION_NAME     = "raw_item"
	CRYPTO_PRICE_COLLECTION_NAME = "crypto_price"
	CRYPTO_SPAM_COLLECTION_NAME  = "crypto_spam"

	//ExNasdaq defines the string NASDAQ
	ExNasdaq string = "NASDAQ"
	//ExNyse defines the string NYSE
	ExNyse string = "NYSE"
	//ExNyseArca defines the string NYSEARCA
	ExNyseArca string = "NYSEARCA"
	//ExCurrency defines the string CURRENCY
	ExCurrency string = "CURRENCY"
	//ExOtc defines the string OTC
	ExOtc string = "OTC"

	//SMA defines the string SMA
	SMA string = "SMA"
	//EMA defines the string EMA
	EMA string = "EMA"
	//RSI defines the string RSI
	RSI string = "RSI"
)

var (
	//PerfPeriods defines the performance periods
	PerfPeriods []string = []string{"1W", "1M", "3M", "6M", "YTD", "1Y", "2Y", "3Y", "5Y"}
	//RSIPeriods defines the RSI periods
	RSIPeriods []int = []int{5, 9, 14, 20, 26}
	//SMAPeriods defines the SMA periods
	SMAPeriods []int = []int{5, 10, 20, 50, 100, 200}
	//EMAPeriods defines the EMA periods
	EMAPeriods []int = []int{5, 9, 12, 21, 26, 50, 200}
)

// Granularity constants
const (
	GranularityDaily   = "1d"
	GranularityHourly  = "1h"
	GranularityFiveMin = "5m"
	GranularityOneMin  = "1m"
)

// Indicator type constants
const (
	IndicatorTypeSMA  = "sma"
	IndicatorTypeEMA  = "ema"
	IndicatorTypeRSI  = "rsi"
	IndicatorTypeMACD = "macd"
	IndicatorTypeBB   = "bollinger_bands"
)
