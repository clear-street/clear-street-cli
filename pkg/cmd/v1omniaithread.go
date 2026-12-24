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

var v1OmniAIThreadsCreateMessage = requestflag.WithInnerFlags(cli.Command{
	Name:    "create-message",
	Usage:   "Append a user message to an existing thread and start an assistant response.\nPoll the returned `response_id` via `GET /omni-ai/responses/{response_id}` for\nassistant output.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "thread-id",
			Required:  true,
			PathParam: "thread_id",
		},
		&requestflag.Flag[string]{
			Name:     "text",
			Usage:    "Follow-up message. Tabs and line breaks are the only allowed control characters.",
			Required: true,
			BodyPath: "text",
		},
		&requestflag.Flag[*int64]{
			Name:     "account-id",
			Usage:    "Selected account for creation or the first account-linked turn. Omit for an unlinked conversation.\nAn existing account link remains authoritative even when another account is selected.",
			BodyPath: "account_id",
		},
		&requestflag.Flag[[]string]{
			Name:     "capability",
			BodyPath: "capabilities",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "context",
			Usage:    "Client snapshots attached to one instant-chat user message.\n\nContext is separate from visible message text and does not grant account access.\nThe compact JSON representation must not exceed 64 KiB.",
			BodyPath: "context",
		},
	},
	Action:          handleV1OmniAIThreadsCreateMessage,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"context": {
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "context.items",
			Usage:      "One to four snapshots. Each snapshot's data may contain at most 32 levels of nesting.",
			InnerField: "items",
		},
	},
})

var v1OmniAIThreadsCreateThread = requestflag.WithInnerFlags(cli.Command{
	Name:    "create-thread",
	Usage:   "Atomically create a conversation and submit its first user turn. Use `instant`\nwith `text` for a prompt, or `deep_insights` with a ticker `target` and optional\n`thesis` for long-form research.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "type",
			Usage:    "Thread creation mode.",
			Required: true,
			BodyPath: "type",
		},
		&requestflag.Flag[*int64]{
			Name:     "account-id",
			Usage:    "Selected account for creation or the first account-linked turn. Omit for an unlinked conversation.\nAn existing account link remains authoritative even when another account is selected.",
			BodyPath: "account_id",
		},
		&requestflag.Flag[[]string]{
			Name:     "capability",
			BodyPath: "capabilities",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "context",
			Usage:    "Client snapshots attached to one instant-chat user message.\n\nContext is separate from visible message text and does not grant account access.\nThe compact JSON representation must not exceed 64 KiB.",
			BodyPath: "context",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "target",
			Usage:    "Deep-insights target payload.",
			BodyPath: "target",
		},
		&requestflag.Flag[*string]{
			Name:     "text",
			Usage:    "Instant-chat message. Tabs and line breaks are the only allowed control characters.",
			BodyPath: "text",
		},
		&requestflag.Flag[*string]{
			Name:     "thesis",
			Usage:    "Research thesis. Tabs and line breaks are the only allowed control characters.",
			BodyPath: "thesis",
		},
	},
	Action:          handleV1OmniAIThreadsCreateThread,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"context": {
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "context.items",
			Usage:      "One to four snapshots. Each snapshot's data may contain at most 32 levels of nesting.",
			InnerField: "items",
		},
	},
	"target": {
		&requestflag.InnerFlag[string]{
			Name:       "target.ticker",
			InnerField: "ticker",
		},
		&requestflag.InnerFlag[string]{
			Name:       "target.type",
			Usage:      "Deep-insights target type. Launch supports ticker-only.",
			InnerField: "type",
		},
	},
})

var v1OmniAIThreadsGetMessages = cli.Command{
	Name:    "get-messages",
	Usage:   "List finalized messages, including messages created before the account link.\nReturn the latest page by default, in chronological order within each page. Use\nthe returned page token to navigate history.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "thread-id",
			Required:  true,
			PathParam: "thread_id",
		},
		&requestflag.Flag[int64]{
			Name:      "account-id",
			Usage:     "Lists only conversations for this account, or unlinked conversations when omitted.\nOther reads authorize the resource's linked account.\nOmit when no account is selected; empty values and the string null are invalid.",
			QueryPath: "account_id",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "The number of items to return per page. Only used when page_token is not provided. A value of 0 is rejected; a value above the maximum is treated as the maximum.",
			Default:   100,
			QueryPath: "page_size",
		},
		&requestflag.Flag[string]{
			Name:      "page-token",
			Usage:     "Token for retrieving the next or previous page of results. Contains encoded pagination state; when provided, page_size is ignored.",
			QueryPath: "page_token",
		},
	},
	Action:          handleV1OmniAIThreadsGetMessages,
	HideHelpCommand: true,
}

var v1OmniAIThreadsGetThreadByID = cli.Command{
	Name:    "get-thread-by-id",
	Usage:   "Read an owned thread's metadata. Use `GET /omni-ai/threads/{thread_id}/messages`\nfor conversation history.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "thread-id",
			Required:  true,
			PathParam: "thread_id",
		},
		&requestflag.Flag[int64]{
			Name:      "account-id",
			Usage:     "Lists only conversations for this account, or unlinked conversations when omitted.\nOther reads authorize the resource's linked account.\nOmit when no account is selected; empty values and the string null are invalid.",
			QueryPath: "account_id",
		},
	},
	Action:          handleV1OmniAIThreadsGetThreadByID,
	HideHelpCommand: true,
}

var v1OmniAIThreadsGetThreadResponse = cli.Command{
	Name:    "get-thread-response",
	Usage:   "Returns the running response, or else the next queued response. Poll it while a\nthread is open to follow every response in order, including answers that start\nwithout a request: a response with no `user_message_id` presents a background\nresult, such as a subagent's report. Refresh messages when any response ends. An\nidle owned thread returns HTTP 200 with `data: null`.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "thread-id",
			Required:  true,
			PathParam: "thread_id",
		},
		&requestflag.Flag[int64]{
			Name:      "account-id",
			Usage:     "Lists only conversations for this account, or unlinked conversations when omitted.\nOther reads authorize the resource's linked account.\nOmit when no account is selected; empty values and the string null are invalid.",
			QueryPath: "account_id",
		},
	},
	Action:          handleV1OmniAIThreadsGetThreadResponse,
	HideHelpCommand: true,
}

var v1OmniAIThreadsGetThreads = cli.Command{
	Name:    "get-threads",
	Usage:   "List authorized conversation metadata, most recently active first (by\n`updated_at`, which a new message moves). Use `page_size` and `page_token` for\npagination, and the messages endpoint for conversation history. A thread that\ngets a message while you page moves to the first page.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[int64]{
			Name:      "account-id",
			Usage:     "Lists only conversations for this account, or unlinked conversations when omitted.\nOther reads authorize the resource's linked account.\nOmit when no account is selected; empty values and the string null are invalid.",
			QueryPath: "account_id",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "The number of items to return per page. Only used when page_token is not provided. A value of 0 is rejected; a value above the maximum is treated as the maximum.",
			Default:   100,
			QueryPath: "page_size",
		},
		&requestflag.Flag[string]{
			Name:      "page-token",
			Usage:     "Token for retrieving the next or previous page of results. Contains encoded pagination state; when provided, page_size is ignored.",
			QueryPath: "page_token",
		},
	},
	Action:          handleV1OmniAIThreadsGetThreads,
	HideHelpCommand: true,
}

func handleV1OmniAIThreadsCreateMessage(ctx context.Context, cmd *cli.Command) error {
	client := clearstreet.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("thread-id") && len(unusedArgs) > 0 {
		cmd.Set("thread-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := clearstreet.V1OmniAIThreadNewMessageParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1.OmniAI.Threads.NewMessage(
		ctx,
		cmd.Value("thread-id").(string),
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
		Title:          "v1:omni-ai:threads create-message",
		Transform:      transform,
	})
}

func handleV1OmniAIThreadsCreateThread(ctx context.Context, cmd *cli.Command) error {
	client := clearstreet.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := clearstreet.V1OmniAIThreadNewThreadParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1.OmniAI.Threads.NewThread(ctx, params, options...)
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
		Title:          "v1:omni-ai:threads create-thread",
		Transform:      transform,
	})
}

func handleV1OmniAIThreadsGetMessages(ctx context.Context, cmd *cli.Command) error {
	client := clearstreet.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("thread-id") && len(unusedArgs) > 0 {
		cmd.Set("thread-id", unusedArgs[0])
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

	params := clearstreet.V1OmniAIThreadGetMessagesParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1.OmniAI.Threads.GetMessages(
		ctx,
		cmd.Value("thread-id").(string),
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
		Title:          "v1:omni-ai:threads get-messages",
		Transform:      transform,
	})
}

func handleV1OmniAIThreadsGetThreadByID(ctx context.Context, cmd *cli.Command) error {
	client := clearstreet.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("thread-id") && len(unusedArgs) > 0 {
		cmd.Set("thread-id", unusedArgs[0])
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

	params := clearstreet.V1OmniAIThreadGetThreadByIDParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1.OmniAI.Threads.GetThreadByID(
		ctx,
		cmd.Value("thread-id").(string),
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
		Title:          "v1:omni-ai:threads get-thread-by-id",
		Transform:      transform,
	})
}

func handleV1OmniAIThreadsGetThreadResponse(ctx context.Context, cmd *cli.Command) error {
	client := clearstreet.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("thread-id") && len(unusedArgs) > 0 {
		cmd.Set("thread-id", unusedArgs[0])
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

	params := clearstreet.V1OmniAIThreadGetThreadResponseParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1.OmniAI.Threads.GetThreadResponse(
		ctx,
		cmd.Value("thread-id").(string),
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
		Title:          "v1:omni-ai:threads get-thread-response",
		Transform:      transform,
	})
}

func handleV1OmniAIThreadsGetThreads(ctx context.Context, cmd *cli.Command) error {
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

	params := clearstreet.V1OmniAIThreadGetThreadsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1.OmniAI.Threads.GetThreads(ctx, params, options...)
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
		Title:          "v1:omni-ai:threads get-threads",
		Transform:      transform,
	})
}
