// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/clear-street/clear-street-cli/internal/apiquery"
	"github.com/clear-street/clear-street-cli/internal/requestflag"
	"github.com/clear-street/clear-street-go"
	"github.com/clear-street/clear-street-go/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var v1InstrumentDataGetAllInstrumentEvents = requestflag.WithInnerFlags(cli.Command{
	Name:    "get-all-instrument-events",
	Usage:   "List instrument events across all securities, grouped by date. Results are\npaginated via `page_size` / `page_token`; a date's events may span two pages.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]string]{
			Name:      "event-type",
			Usage:     "Filter by event type(s). Comma-delimited list. Example: `event_types=EARNINGS,IPO`.",
			QueryPath: "event_types",
		},
		&requestflag.Flag[string]{
			Name:      "from-date",
			Usage:     "The start date for the query range, inclusive (YYYY-MM-DD).",
			QueryPath: "from_date",
		},
		&requestflag.Flag[[]string]{
			Name:      "instrument-id",
			Usage:     "Filter by instrument. Comma-separated instrument IDs (UUID) or symbols (equity tickers or OSI option symbols). Example: `instrument_ids=550e8400-e29b-41d4-a716-446655440000,AAPL`.",
			QueryPath: "instrument_ids",
		},
		&requestflag.Flag[map[string]any]{
			Name:      "market-cap",
			QueryPath: "market_cap",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "The number of items to return per page. Only used when page_token is not provided. A value of 0 is rejected; a value above the maximum is treated as the maximum.",
			Default:   1000,
			QueryPath: "page_size",
		},
		&requestflag.Flag[string]{
			Name:      "page-token",
			Usage:     "Token for retrieving the next or previous page of results. Contains encoded pagination state; when provided, page_size is ignored.",
			QueryPath: "page_token",
		},
		&requestflag.Flag[string]{
			Name:      "to-date",
			Usage:     "The end date for the query range, inclusive (YYYY-MM-DD).",
			QueryPath: "to_date",
		},
	},
	Action:          handleV1InstrumentDataGetAllInstrumentEvents,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"market-cap": {
		&requestflag.InnerFlag[float64]{
			Name:       "market-cap.gt",
			Usage:      "Return only rows where the instrument's current market cap in USD is strictly greater than the given value. Events for instruments with no market cap are excluded. Market cap is refreshed from fundamentals, not live. Send a plain non-negative number (no scientific notation). See [Range filters](https://docs.clearstreet.com/guides/api-fundamentals#range-filters) for combining bounds. Returns 400 if the resulting range is inverted.",
			InnerField: "gt",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "market-cap.gte",
			Usage:      "Return only rows where the instrument's current market cap in USD is greater than or equal to the given value. Events for instruments with no market cap are excluded. Market cap is refreshed from fundamentals, not live. Send a plain non-negative number (no scientific notation). See [Range filters](https://docs.clearstreet.com/guides/api-fundamentals#range-filters) for combining bounds. Returns 400 if the resulting range is inverted.",
			InnerField: "gte",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "market-cap.lt",
			Usage:      "Return only rows where the instrument's current market cap in USD is strictly less than the given value. Events for instruments with no market cap are excluded. Market cap is refreshed from fundamentals, not live. Send a plain non-negative number (no scientific notation). See [Range filters](https://docs.clearstreet.com/guides/api-fundamentals#range-filters) for combining bounds. Returns 400 if the resulting range is inverted.",
			InnerField: "lt",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "market-cap.lte",
			Usage:      "Return only rows where the instrument's current market cap in USD is less than or equal to the given value. Events for instruments with no market cap are excluded. Market cap is refreshed from fundamentals, not live. Send a plain non-negative number (no scientific notation). See [Range filters](https://docs.clearstreet.com/guides/api-fundamentals#range-filters) for combining bounds. Returns 400 if the resulting range is inverted.",
			InnerField: "lte",
		},
	},
})

var v1InstrumentDataGetInstrumentAnalystConsensus = cli.Command{
	Name:    "get-instrument-analyst-consensus",
	Usage:   "Retrieves analyst ratings and price targets for an instrument.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "instrument-id",
			Usage:     "Instrument identifier: either an instrument UUID or a symbol (symbol for equities, OSI for options). Non-UUID inputs are resolved server-side.",
			Required:  true,
			PathParam: "instrument_id",
		},
		&requestflag.Flag[any]{
			Name:      "from",
			Usage:     "The start date for the query range, inclusive (YYYY-MM-DD)",
			QueryPath: "from",
		},
		&requestflag.Flag[any]{
			Name:      "to",
			Usage:     "The end date for the query range, inclusive (YYYY-MM-DD)",
			QueryPath: "to",
		},
	},
	Action:          handleV1InstrumentDataGetInstrumentAnalystConsensus,
	HideHelpCommand: true,
}

var v1InstrumentDataGetInstrumentBalanceSheetStatements = cli.Command{
	Name:    "get-instrument-balance-sheet-statements",
	Usage:   "Get balance sheet statements for an instrument.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "instrument-id",
			Usage:     "Instrument identifier: either an instrument UUID or a symbol (symbol for equities, OSI for options). Non-UUID inputs are resolved server-side.",
			Required:  true,
			PathParam: "instrument_id",
		},
		&requestflag.Flag[string]{
			Name:      "from-date",
			Usage:     "The start date for the query range, inclusive (YYYY-MM-DD).",
			QueryPath: "from_date",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "The number of items to return per page. Only used when page_token is not provided. A value of 0 is rejected; a value above the maximum is treated as the maximum.",
			Default:   1000,
			QueryPath: "page_size",
		},
		&requestflag.Flag[string]{
			Name:      "page-token",
			Usage:     "Token for retrieving the next or previous page of results. Contains encoded pagination state; when provided, page_size is ignored.",
			QueryPath: "page_token",
		},
		&requestflag.Flag[string]{
			Name:      "to-date",
			Usage:     "The end date for the query range, inclusive (YYYY-MM-DD).",
			QueryPath: "to_date",
		},
	},
	Action:          handleV1InstrumentDataGetInstrumentBalanceSheetStatements,
	HideHelpCommand: true,
}

var v1InstrumentDataGetInstrumentCashFlowStatements = cli.Command{
	Name:    "get-instrument-cash-flow-statements",
	Usage:   "Get cash flow statements for an instrument.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "instrument-id",
			Usage:     "Instrument identifier: either an instrument UUID or a symbol (symbol for equities, OSI for options). Non-UUID inputs are resolved server-side.",
			Required:  true,
			PathParam: "instrument_id",
		},
		&requestflag.Flag[string]{
			Name:      "from-date",
			Usage:     "The start date for the query range, inclusive (YYYY-MM-DD).",
			QueryPath: "from_date",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "The number of items to return per page. Only used when page_token is not provided. A value of 0 is rejected; a value above the maximum is treated as the maximum.",
			Default:   1000,
			QueryPath: "page_size",
		},
		&requestflag.Flag[string]{
			Name:      "page-token",
			Usage:     "Token for retrieving the next or previous page of results. Contains encoded pagination state; when provided, page_size is ignored.",
			QueryPath: "page_token",
		},
		&requestflag.Flag[string]{
			Name:      "to-date",
			Usage:     "The end date for the query range, inclusive (YYYY-MM-DD).",
			QueryPath: "to_date",
		},
	},
	Action:          handleV1InstrumentDataGetInstrumentCashFlowStatements,
	HideHelpCommand: true,
}

var v1InstrumentDataGetInstrumentEarningsTranscripts = requestflag.WithInnerFlags(cli.Command{
	Name:    "get-instrument-earnings-transcripts",
	Usage:   "Retrieves earnings call transcripts for a specific instrument, newest fiscal\nperiod first.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "instrument-id",
			Usage:     "Instrument identifier: either an instrument UUID or a symbol (symbol for equities, OSI for options). Non-UUID inputs are resolved server-side.",
			Required:  true,
			PathParam: "instrument_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:      "date",
			QueryPath: "date",
		},
		&requestflag.Flag[any]{
			Name:      "event-date",
			Usage:     "Return only transcripts whose call date is within one day of this earnings event date (`YYYY-MM-DD`). Use an event's `date` to fetch that event's transcript.",
			QueryPath: "event_date",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "The number of items to return per page. Only used when page_token is not provided. A value of 0 is rejected; a value above the maximum is treated as the maximum.",
			Default:   1,
			QueryPath: "page_size",
		},
		&requestflag.Flag[string]{
			Name:      "page-token",
			Usage:     "Token for retrieving the next or previous page of results. Contains encoded pagination state; when provided, page_size is ignored.",
			QueryPath: "page_token",
		},
		&requestflag.Flag[string]{
			Name:      "period",
			Usage:     "Only return the transcript for this fiscal quarter.",
			QueryPath: "period",
		},
		&requestflag.Flag[int64]{
			Name:      "year",
			Usage:     "Only return the transcript for this fiscal year.",
			QueryPath: "year",
		},
	},
	Action:          handleV1InstrumentDataGetInstrumentEarningsTranscripts,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"date": {
		&requestflag.InnerFlag[string]{
			Name:       "date.gt",
			Usage:      "Return only rows where `date` is strictly after the given value. A bare `YYYY-MM-DD` date expands to the end of that day (UTC), so this matches from the start of the following day. See [Range filters](https://docs.clearstreet.com/guides/api-fundamentals#range-filters) for accepted formats, bare-date expansion, and combining bounds. Returns 400 if the resulting range is inverted.",
			InnerField: "gt",
		},
		&requestflag.InnerFlag[string]{
			Name:       "date.gte",
			Usage:      "Return only rows where `date` is on or after the given value. A bare `YYYY-MM-DD` date expands to the start of that day (UTC). See [Range filters](https://docs.clearstreet.com/guides/api-fundamentals#range-filters) for accepted formats, bare-date expansion, and combining bounds. Returns 400 if the resulting range is inverted.",
			InnerField: "gte",
		},
		&requestflag.InnerFlag[string]{
			Name:       "date.lt",
			Usage:      "Return only rows where `date` is strictly before the given value. A bare `YYYY-MM-DD` date expands to the start of that day (UTC). See [Range filters](https://docs.clearstreet.com/guides/api-fundamentals#range-filters) for accepted formats, bare-date expansion, and combining bounds. Returns 400 if the resulting range is inverted.",
			InnerField: "lt",
		},
		&requestflag.InnerFlag[string]{
			Name:       "date.lte",
			Usage:      "Return only rows where `date` is on or before the given value. A bare `YYYY-MM-DD` date expands to the end of that day (UTC), so this matches through the end of that day. See [Range filters](https://docs.clearstreet.com/guides/api-fundamentals#range-filters) for accepted formats, bare-date expansion, and combining bounds. Returns 400 if the resulting range is inverted.",
			InnerField: "lte",
		},
	},
})

var v1InstrumentDataGetInstrumentEvents = cli.Command{
	Name:    "get-instrument-events",
	Usage:   "Retrieves corporate events (earnings, dividends, splits, IPO) for an instrument,\ngrouped by event type. Filter to specific types via `event_types`.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "instrument-id",
			Usage:     "Instrument identifier: either an instrument UUID or a symbol (symbol for equities, OSI for options). Non-UUID inputs are resolved server-side.",
			Required:  true,
			PathParam: "instrument_id",
		},
		&requestflag.Flag[[]string]{
			Name:      "event-type",
			Usage:     "Filter by event type(s). Comma-delimited list. Example: `event_types=EARNINGS,IPO`.",
			QueryPath: "event_types",
		},
		&requestflag.Flag[string]{
			Name:      "from-date",
			Usage:     "The start date for the query range, inclusive (YYYY-MM-DD).",
			QueryPath: "from_date",
		},
		&requestflag.Flag[string]{
			Name:      "to-date",
			Usage:     "The end date for the query range, inclusive (YYYY-MM-DD).",
			QueryPath: "to_date",
		},
	},
	Action:          handleV1InstrumentDataGetInstrumentEvents,
	HideHelpCommand: true,
}

var v1InstrumentDataGetInstrumentFundamentals = cli.Command{
	Name:    "get-instrument-fundamentals",
	Usage:   "Retrieves supplemental fundamentals and company profile data for an instrument.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "instrument-id",
			Usage:     "Instrument identifier: either an instrument UUID or a symbol (symbol for equities, OSI for options). Non-UUID inputs are resolved server-side.",
			Required:  true,
			PathParam: "instrument_id",
		},
	},
	Action:          handleV1InstrumentDataGetInstrumentFundamentals,
	HideHelpCommand: true,
}

var v1InstrumentDataGetInstrumentIncomeStatements = cli.Command{
	Name:    "get-instrument-income-statements",
	Usage:   "Retrieves quarterly income statements for a specific instrument, sorted by\nfiscal period (most recent first).",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "instrument-id",
			Usage:     "Instrument identifier: either an instrument UUID or a symbol (symbol for equities, OSI for options). Non-UUID inputs are resolved server-side.",
			Required:  true,
			PathParam: "instrument_id",
		},
		&requestflag.Flag[string]{
			Name:      "from-date",
			Usage:     "The start date for the query range, inclusive (YYYY-MM-DD).",
			QueryPath: "from_date",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "The number of items to return per page. Only used when page_token is not provided. A value of 0 is rejected; a value above the maximum is treated as the maximum.",
			Default:   1000,
			QueryPath: "page_size",
		},
		&requestflag.Flag[string]{
			Name:      "page-token",
			Usage:     "Token for retrieving the next or previous page of results. Contains encoded pagination state; when provided, page_size is ignored.",
			QueryPath: "page_token",
		},
		&requestflag.Flag[string]{
			Name:      "to-date",
			Usage:     "The end date for the query range, inclusive (YYYY-MM-DD).",
			QueryPath: "to_date",
		},
	},
	Action:          handleV1InstrumentDataGetInstrumentIncomeStatements,
	HideHelpCommand: true,
}

func handleV1InstrumentDataGetAllInstrumentEvents(ctx context.Context, cmd *cli.Command) error {
	client := clearstreet.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := clearstreet.V1InstrumentDataGetAllInstrumentEventsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1.InstrumentData.GetAllInstrumentEvents(ctx, params, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "v1:instrument-data get-all-instrument-events",
		Transform:      transform,
	})
}

func handleV1InstrumentDataGetInstrumentAnalystConsensus(ctx context.Context, cmd *cli.Command) error {
	client := clearstreet.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("instrument-id") && len(unusedArgs) > 0 {
		cmd.Set("instrument-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := clearstreet.V1InstrumentDataGetInstrumentAnalystConsensusParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1.InstrumentData.GetInstrumentAnalystConsensus(
		ctx,
		cmd.Value("instrument-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "v1:instrument-data get-instrument-analyst-consensus",
		Transform:      transform,
	})
}

func handleV1InstrumentDataGetInstrumentBalanceSheetStatements(ctx context.Context, cmd *cli.Command) error {
	client := clearstreet.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("instrument-id") && len(unusedArgs) > 0 {
		cmd.Set("instrument-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := clearstreet.V1InstrumentDataGetInstrumentBalanceSheetStatementsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1.InstrumentData.GetInstrumentBalanceSheetStatements(
		ctx,
		cmd.Value("instrument-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "v1:instrument-data get-instrument-balance-sheet-statements",
		Transform:      transform,
	})
}

func handleV1InstrumentDataGetInstrumentCashFlowStatements(ctx context.Context, cmd *cli.Command) error {
	client := clearstreet.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("instrument-id") && len(unusedArgs) > 0 {
		cmd.Set("instrument-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := clearstreet.V1InstrumentDataGetInstrumentCashFlowStatementsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1.InstrumentData.GetInstrumentCashFlowStatements(
		ctx,
		cmd.Value("instrument-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "v1:instrument-data get-instrument-cash-flow-statements",
		Transform:      transform,
	})
}

func handleV1InstrumentDataGetInstrumentEarningsTranscripts(ctx context.Context, cmd *cli.Command) error {
	client := clearstreet.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("instrument-id") && len(unusedArgs) > 0 {
		cmd.Set("instrument-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := clearstreet.V1InstrumentDataGetInstrumentEarningsTranscriptsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1.InstrumentData.GetInstrumentEarningsTranscripts(
		ctx,
		cmd.Value("instrument-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "v1:instrument-data get-instrument-earnings-transcripts",
		Transform:      transform,
	})
}

func handleV1InstrumentDataGetInstrumentEvents(ctx context.Context, cmd *cli.Command) error {
	client := clearstreet.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("instrument-id") && len(unusedArgs) > 0 {
		cmd.Set("instrument-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := clearstreet.V1InstrumentDataGetInstrumentEventsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1.InstrumentData.GetInstrumentEvents(
		ctx,
		cmd.Value("instrument-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "v1:instrument-data get-instrument-events",
		Transform:      transform,
	})
}

func handleV1InstrumentDataGetInstrumentFundamentals(ctx context.Context, cmd *cli.Command) error {
	client := clearstreet.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("instrument-id") && len(unusedArgs) > 0 {
		cmd.Set("instrument-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1.InstrumentData.GetInstrumentFundamentals(ctx, cmd.Value("instrument-id").(string), options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "v1:instrument-data get-instrument-fundamentals",
		Transform:      transform,
	})
}

func handleV1InstrumentDataGetInstrumentIncomeStatements(ctx context.Context, cmd *cli.Command) error {
	client := clearstreet.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("instrument-id") && len(unusedArgs) > 0 {
		cmd.Set("instrument-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := clearstreet.V1InstrumentDataGetInstrumentIncomeStatementsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1.InstrumentData.GetInstrumentIncomeStatements(
		ctx,
		cmd.Value("instrument-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "v1:instrument-data get-instrument-income-statements",
		Transform:      transform,
	})
}
