package protoconfig

import (
	"strings"
	"uuid"

	"github.com/dogmatiq/dogma"
	"github.com/dogmatiq/enginekit/config"
	"github.com/dogmatiq/enginekit/message"
	"github.com/dogmatiq/protobuf/configpb"
	"github.com/dogmatiq/protobuf/uuidpb"
)

// FromApplication returns the [configpb.Application] that describes app.
//
// It doesn't say whether a projection handler supports compaction or reset,
// because the configuration doesn't hold that.
func FromApplication(app *config.Application) *configpb.Application {
	var handlers []*configpb.Handler
	for _, h := range app.Handlers() {
		handlers = append(handlers, fromHandler(h))
	}

	b := configpb.NewApplicationBuilder().
		WithIdentity(app.Identity()).
		WithHandlers(handlers).
		WithMessageTypes(messageTypesOf(app))

	if name, ok := app.EntityProperties().TypeName.TryGet(); ok {
		b.WithGoType(name)
	}

	return b.Build()
}

// messageTypesOf returns the [configpb.MessageType] that describes each message
// type in the routes of app's handlers, once each.
func messageTypesOf(app *config.Application) []*configpb.MessageType {
	var (
		seen         = map[uuid.UUID]struct{}{}
		messageTypes []*configpb.MessageType
	)

	for route := range app.RouteSet().Routes() {
		id := route.MessageTypeID.Get().AsStd()
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}

		name := message.Name(route.MessageTypeName.Get())

		messageTypes = append(
			messageTypes,
			configpb.NewMessageTypeBuilder().
				WithId(uuidpb.FromStd(id)).
				WithName(name.Unqualified()).
				WithQualifiedName(strings.TrimPrefix(string(name), "*")).
				WithKind(
					message.MapByKind(
						route.RouteType.Get().MessageKind(),
						configpb.MessageKind_MESSAGE_KIND_COMMAND,
						configpb.MessageKind_MESSAGE_KIND_EVENT,
						configpb.MessageKind_MESSAGE_KIND_DEADLINE,
					),
				).
				Build(),
		)
	}

	return messageTypes
}

// fromHandler returns the [configpb.Handler] that describes h.
func fromHandler(h config.Handler) *configpb.Handler {
	var routes []*configpb.Route

	for route := range h.RouteSet().Routes() {
		routes = append(
			routes,
			configpb.NewRouteBuilder().
				WithMessageTypeId(route.MessageTypeID.Get().AsProto()).
				WithRouteType(
					config.MapByRouteType(
						route.RouteType.Get(),
						configpb.RouteType_ROUTE_TYPE_HANDLES_COMMAND,
						configpb.RouteType_ROUTE_TYPE_HANDLES_EVENT,
						configpb.RouteType_ROUTE_TYPE_EXECUTES_COMMAND,
						configpb.RouteType_ROUTE_TYPE_RECORDS_EVENT,
						configpb.RouteType_ROUTE_TYPE_SCHEDULES_DEADLINE,
					),
				).
				Build(),
		)
	}

	b := configpb.NewHandlerBuilder().
		WithIdentity(h.Identity()).
		WithType(
			config.MapByHandlerType(
				h.HandlerType(),
				configpb.HandlerType_HANDLER_TYPE_AGGREGATE,
				configpb.HandlerType_HANDLER_TYPE_PROCESS,
				configpb.HandlerType_HANDLER_TYPE_INTEGRATION,
				configpb.HandlerType_HANDLER_TYPE_PROJECTION,
			),
		).
		WithRoutes(routes).
		WithIsDisabled(h.IsDisabled()).
		WithConcurrencyPreference(concurrencyPreferenceOf(h))

	if name, ok := h.HandlerProperties().TypeName.TryGet(); ok {
		b.WithGoType(name)
	}

	return b.Build()
}

// concurrencyPreferenceOf returns the concurrency preference of h. Only
// integration and projection handlers have one.
func concurrencyPreferenceOf(h config.Handler) configpb.ConcurrencyPreference {
	return config.MapByHandlerTypeOf(
		h,
		func(*config.Aggregate) configpb.ConcurrencyPreference {
			return configpb.ConcurrencyPreference_CONCURRENCY_PREFERENCE_UNSPECIFIED
		},
		func(*config.Process) configpb.ConcurrencyPreference {
			return configpb.ConcurrencyPreference_CONCURRENCY_PREFERENCE_UNSPECIFIED
		},
		func(h *config.Integration) configpb.ConcurrencyPreference {
			return fromDogma(h.ConcurrencyPreference())
		},
		func(h *config.Projection) configpb.ConcurrencyPreference {
			return fromDogma(h.ConcurrencyPreference())
		},
	)
}

// fromDogma returns the [configpb.ConcurrencyPreference] for p.
func fromDogma(p dogma.ConcurrencyPreference) configpb.ConcurrencyPreference {
	switch p {
	case dogma.MaximizeConcurrency:
		return configpb.ConcurrencyPreference_CONCURRENCY_PREFERENCE_MAXIMIZE
	case dogma.MinimizeConcurrency:
		return configpb.ConcurrencyPreference_CONCURRENCY_PREFERENCE_MINIMIZE
	default:
		panic("unrecognized concurrency preference")
	}
}
