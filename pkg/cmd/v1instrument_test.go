// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/clear-street/clear-street-cli/internal/mocktest"
	"github.com/clear-street/clear-street-cli/internal/requestflag"
)

func TestV1InstrumentsGetInstrumentByID(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"v1:instruments", "get-instrument-by-id",
			"--instrument-id", "x",
			"--include-options-expiry-dates=true",
		)
	})
}

func TestV1InstrumentsGetInstruments(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"v1:instruments", "get-instruments",
			"--easy-to-borrow=true",
			"--instrument-id", "x",
			"--instrument-type", "COMMON_STOCK",
			"--is-liquidation-only=true",
			"--is-marginable=true",
			"--is-ptp=true",
			"--is-short-prohibited=true",
			"--is-threshold-security=true",
			"--page-size", "1",
			"--page-token", "U3RhaW5sZXNzIHJvY2tz",
		)
	})
}

func TestV1InstrumentsGetOptionContracts(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"v1:instruments", "get-option-contracts",
			"--contract-id", "x",
			"--contract-type", "CALL",
			"--expiry", "'2019-12-27'",
			"--is-settle-on-open=true",
			"--page-size", "1",
			"--page-token", "U3RhaW5sZXNzIHJvY2tz",
			"--root", "root",
			"--underlier", "underlier",
			"--underlying-instrument-id", "x",
		)
	})
}

func TestV1InstrumentsGetPredictionCategories(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"v1:instruments", "get-prediction-categories",
		)
	})
}

func TestV1InstrumentsGetPredictionEvents(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"v1:instruments", "get-prediction-events",
			"--category", "string",
			"--close-at", "{gt: gt, gte: gte, lt: lt, lte: lte}",
			"--event-at", "{gt: gt, gte: gte, lt: lt, lte: lte}",
			"--event-code", "string",
			"--frequency", "FIFTEEN_MIN",
			"--include-markets=true",
			"--include-settled=true",
			"--league", "string",
			"--market-id", "string",
			"--market-type", "string",
			"--min-volume-24h", "min_volume_24h",
			"--open-at", "{gt: gt, gte: gte, lt: lt, lte: lte}",
			"--page-size", "1",
			"--page-token", "U3RhaW5sZXNzIHJvY2tz",
			"--search", "search",
			"--series-code", "string",
			"--sort-by", "OPEN_AT",
			"--sort-direction", "ASC",
			"--status", "ACTIVE",
			"--tag", "string",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(v1InstrumentsGetPredictionEvents)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"v1:instruments", "get-prediction-events",
			"--category", "string",
			"--close-at.gt", "gt",
			"--close-at.gte", "gte",
			"--close-at.lt", "lt",
			"--close-at.lte", "lte",
			"--event-at.gt", "gt",
			"--event-at.gte", "gte",
			"--event-at.lt", "lt",
			"--event-at.lte", "lte",
			"--event-code", "string",
			"--frequency", "FIFTEEN_MIN",
			"--include-markets=true",
			"--include-settled=true",
			"--league", "string",
			"--market-id", "string",
			"--market-type", "string",
			"--min-volume-24h", "min_volume_24h",
			"--open-at.gt", "gt",
			"--open-at.gte", "gte",
			"--open-at.lt", "lt",
			"--open-at.lte", "lte",
			"--page-size", "1",
			"--page-token", "U3RhaW5sZXNzIHJvY2tz",
			"--search", "search",
			"--series-code", "string",
			"--sort-by", "OPEN_AT",
			"--sort-direction", "ASC",
			"--status", "ACTIVE",
			"--tag", "string",
		)
	})
}

func TestV1InstrumentsGetPredictionMarkets(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"v1:instruments", "get-prediction-markets",
			"--event-code", "event_code",
			"--market-id", "string",
			"--min-volume-24h", "min_volume_24h",
			"--page-size", "1",
			"--page-token", "U3RhaW5sZXNzIHJvY2tz",
			"--sort-by", "VOLUME",
			"--sort-direction", "ASC",
			"--status", "OPEN",
		)
	})
}

func TestV1InstrumentsGetPredictionSeries(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"v1:instruments", "get-prediction-series",
			"--category", "string",
			"--page-size", "1",
			"--page-token", "U3RhaW5sZXNzIHJvY2tz",
		)
	})
}

func TestV1InstrumentsSearchInstruments(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"v1:instruments", "search-instruments",
			"--q", "q",
			"--asset-class", "asset_class",
			"--country", "country",
			"--currency", "currency",
			"--include-inactive=true",
			"--include-ptp=true",
			"--page-size", "1",
			"--page-token", "U3RhaW5sZXNzIHJvY2tz",
		)
	})
}
