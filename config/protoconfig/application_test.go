package protoconfig_test

import (
	"maps"
	"testing"
	"uuid"

	"github.com/dogmatiq/dogma"
	. "github.com/dogmatiq/enginekit/config/protoconfig"
	"github.com/dogmatiq/enginekit/config/runtimeconfig"
	. "github.com/dogmatiq/enginekit/enginetest/stubs"
	"github.com/dogmatiq/protobuf/configpb"
)

func TestFromApplication(t *testing.T) {
	var (
		commandA  = MessageTypeID[*CommandStub[TypeA]]()
		commandB  = MessageTypeID[*CommandStub[TypeB]]()
		eventA    = MessageTypeID[*EventStub[TypeA]]()
		eventB    = MessageTypeID[*EventStub[TypeB]]()
		deadlineA = MessageTypeID[*DeadlineStub[TypeA]]()
	)

	app := FromApplication(
		runtimeconfig.FromApplication(
			&ApplicationStub{
				ConfigureFunc: func(c dogma.ApplicationConfigurer) {
					c.Identity("app", "d9a1f0c4-6b1e-4f6b-8d52-1c3a7e5b9f10")
					c.Routes(
						dogma.ViaAggregate(
							&AggregateMessageHandlerStub[*AggregateRootStub]{
								ConfigureFunc: func(c dogma.AggregateConfigurer) {
									c.Identity("aggregate", "0f4e2a77-1d3c-4a58-9b6e-2e8c5d7a1b31")
									c.Routes(
										dogma.HandlesCommand[*CommandStub[TypeA]](),
										dogma.RecordsEvent[*EventStub[TypeA]](),
									)
								},
							},
						),
						dogma.ViaProcess(
							&ProcessMessageHandlerStub[*ProcessRootStub]{
								ConfigureFunc: func(c dogma.ProcessConfigurer) {
									c.Identity("process", "5c2d9e18-7a4b-4c63-8e0f-3b1a6d4c8e42")
									c.Routes(
										dogma.HandlesEvent[*EventStub[TypeA]](),
										dogma.ExecutesCommand[*CommandStub[TypeB]](),
										dogma.SchedulesDeadline[*DeadlineStub[TypeA]](),
									)
								},
							},
						),
						dogma.ViaIntegration(
							&IntegrationMessageHandlerStub{
								ConfigureFunc: func(c dogma.IntegrationConfigurer) {
									c.Identity("integration", "a37b6c10-8e2d-4d79-9f41-4c2b7e6d9a53")
									c.Routes(
										dogma.HandlesCommand[*CommandStub[TypeB]](),
										dogma.RecordsEvent[*EventStub[TypeB]](),
									)
									c.ConcurrencyPreference(dogma.MinimizeConcurrency)
									c.Disable()
								},
							},
						),
						dogma.ViaProjection(
							&ProjectionMessageHandlerStub{
								ConfigureFunc: func(c dogma.ProjectionConfigurer) {
									c.Identity("projection", "e84c7d21-9f3e-4e8a-a052-5d3c8f7e0b64")
									c.Routes(
										dogma.HandlesEvent[*EventStub[TypeA]](),
										dogma.HandlesEvent[*EventStub[TypeB]](),
									)
								},
							},
						),
					)
				},
			},
		),
	)

	handlers := map[string]*configpb.Handler{}
	for _, h := range app.GetHandlers() {
		handlers[h.GetIdentity().GetName()] = h
	}

	t.Run("it gives the application's identity and Go type", func(t *testing.T) {
		if got, want := app.GetIdentity().GetName(), "app"; got != want {
			t.Fatalf("unexpected name: got %q, want %q", got, want)
		}

		if got, want := app.GetIdentity().GetKey().AsStd().String(), "d9a1f0c4-6b1e-4f6b-8d52-1c3a7e5b9f10"; got != want {
			t.Fatalf("unexpected key: got %s, want %s", got, want)
		}

		if app.GetGoType() == "" {
			t.Fatal("expected the application's Go type")
		}
	})

	t.Run("it gives every handler", func(t *testing.T) {
		if got, want := len(handlers), 4; got != want {
			t.Fatalf("unexpected number of handlers: got %d, want %d", got, want)
		}

		for name, h := range handlers {
			if h.GetGoType() == "" {
				t.Fatalf("expected the Go type of %s", name)
			}
		}
	})

	t.Run("it gives each message type that the handlers' routes use, once", func(t *testing.T) {
		const stubsPkg = "github.com/dogmatiq/enginekit/enginetest/stubs"

		type messageType struct {
			Name          string
			QualifiedName string
			Kind          configpb.MessageKind
		}

		want := map[uuid.UUID]messageType{
			commandA: {
				Name:          "CommandStub[TypeA]",
				QualifiedName: stubsPkg + ".CommandStub[" + stubsPkg + ".TypeA]",
				Kind:          configpb.MessageKind_MESSAGE_KIND_COMMAND,
			},
			commandB: {
				Name:          "CommandStub[TypeB]",
				QualifiedName: stubsPkg + ".CommandStub[" + stubsPkg + ".TypeB]",
				Kind:          configpb.MessageKind_MESSAGE_KIND_COMMAND,
			},
			eventA: {
				Name:          "EventStub[TypeA]",
				QualifiedName: stubsPkg + ".EventStub[" + stubsPkg + ".TypeA]",
				Kind:          configpb.MessageKind_MESSAGE_KIND_EVENT,
			},
			eventB: {
				Name:          "EventStub[TypeB]",
				QualifiedName: stubsPkg + ".EventStub[" + stubsPkg + ".TypeB]",
				Kind:          configpb.MessageKind_MESSAGE_KIND_EVENT,
			},
			deadlineA: {
				Name:          "DeadlineStub[TypeA]",
				QualifiedName: stubsPkg + ".DeadlineStub[" + stubsPkg + ".TypeA]",
				Kind:          configpb.MessageKind_MESSAGE_KIND_DEADLINE,
			},
		}

		got := map[uuid.UUID]messageType{}

		for _, mt := range app.GetMessageTypes() {
			id := mt.GetId().AsStd()
			if _, ok := got[id]; ok {
				t.Fatalf("message type %s appears more than once", id)
			}

			got[id] = messageType{
				Name:          mt.GetName(),
				QualifiedName: mt.GetQualifiedName(),
				Kind:          mt.GetKind(),
			}
		}

		if !maps.Equal(want, got) {
			t.Fatalf("unexpected message types: got %v, want %v", got, want)
		}
	})

	t.Run("it gives the type of each handler", func(t *testing.T) {
		want := map[string]configpb.HandlerType{
			"aggregate":   configpb.HandlerType_HANDLER_TYPE_AGGREGATE,
			"process":     configpb.HandlerType_HANDLER_TYPE_PROCESS,
			"integration": configpb.HandlerType_HANDLER_TYPE_INTEGRATION,
			"projection":  configpb.HandlerType_HANDLER_TYPE_PROJECTION,
		}

		for name, handlerType := range want {
			if got := handlers[name].GetType(); got != handlerType {
				t.Fatalf("unexpected type of %s: got %s, want %s", name, got, handlerType)
			}
		}
	})

	t.Run("it gives the routes of each handler", func(t *testing.T) {
		want := map[string]map[uuid.UUID]configpb.RouteType{
			"aggregate": {
				commandA: configpb.RouteType_ROUTE_TYPE_HANDLES_COMMAND,
				eventA:   configpb.RouteType_ROUTE_TYPE_RECORDS_EVENT,
			},
			"process": {
				eventA:    configpb.RouteType_ROUTE_TYPE_HANDLES_EVENT,
				commandB:  configpb.RouteType_ROUTE_TYPE_EXECUTES_COMMAND,
				deadlineA: configpb.RouteType_ROUTE_TYPE_SCHEDULES_DEADLINE,
			},
			"integration": {
				commandB: configpb.RouteType_ROUTE_TYPE_HANDLES_COMMAND,
				eventB:   configpb.RouteType_ROUTE_TYPE_RECORDS_EVENT,
			},
			"projection": {
				eventA: configpb.RouteType_ROUTE_TYPE_HANDLES_EVENT,
				eventB: configpb.RouteType_ROUTE_TYPE_HANDLES_EVENT,
			},
		}

		got := map[string]map[uuid.UUID]configpb.RouteType{}

		for name, h := range handlers {
			got[name] = map[uuid.UUID]configpb.RouteType{}

			for _, r := range h.GetRoutes() {
				got[name][r.GetMessageTypeId().AsStd()] = r.GetRouteType()
			}
		}

		if !maps.EqualFunc(want, got, maps.Equal) {
			t.Fatalf("unexpected routes: got %v, want %v", got, want)
		}
	})

	t.Run("it gives a concurrency preference only to integration and projection handlers", func(t *testing.T) {
		want := map[string]configpb.ConcurrencyPreference{
			"aggregate":   configpb.ConcurrencyPreference_CONCURRENCY_PREFERENCE_UNSPECIFIED,
			"process":     configpb.ConcurrencyPreference_CONCURRENCY_PREFERENCE_UNSPECIFIED,
			"integration": configpb.ConcurrencyPreference_CONCURRENCY_PREFERENCE_MINIMIZE,
			"projection":  configpb.ConcurrencyPreference_CONCURRENCY_PREFERENCE_MAXIMIZE,
		}

		for name, preference := range want {
			if got := handlers[name].GetConcurrencyPreference(); got != preference {
				t.Fatalf("unexpected concurrency preference of %s: got %s, want %s", name, got, preference)
			}
		}
	})

	t.Run("it says which handlers are disabled", func(t *testing.T) {
		for name, h := range handlers {
			if got, want := h.GetIsDisabled(), name == "integration"; got != want {
				t.Fatalf("unexpected disabled flag of %s: got %t, want %t", name, got, want)
			}
		}
	})

	t.Run("it leaves out whether a projection supports compaction or reset", func(t *testing.T) {
		h := handlers["projection"]

		if h.HasSupportsCompaction() || h.HasSupportsReset() {
			t.Fatal("expected neither to be present")
		}
	})
}
