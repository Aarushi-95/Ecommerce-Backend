package statemachine

import (
	"context"
	"fmt"

	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/types"
	"github.com/ecommerce/backend/internal/orders/model"
)

// State interface

// State represents a single node in the Order state machine.
type State interface {
	// GetStatus returns the domain status this state represents.
	GetStatus() types.OrderStatus
	// Validate checks whether this state can be entered given the order.
	Validate(order *model.Order) error
	// Next performs the state-transition side-effects (called by StateContext).
	Next(ctx context.Context, sc *StateContext) error
}

// StateContext — orchestrates transitions

// StateContext holds the current state and all dependencies needed by states.
type StateContext struct {
	current      State
	order        *model.Order
	onTransition func(ctx context.Context, order *model.Order, from, to types.OrderStatus) error
}

// NewStateContext creates a StateContext for the given order, resolving the
// current concrete state from the order's persisted status.
func NewStateContext(
	order *model.Order,
	onTransition func(ctx context.Context, order *model.Order, from, to types.OrderStatus) error,
) (*StateContext, error) {
	state, err := resolveState(types.OrderStatus(order.Status))
	if err != nil {
		return nil, err
	}
	return &StateContext{current: state, order: order, onTransition: onTransition}, nil
}

// Transition attempts to move the order to the target status.
// It validates the edge, calls the new state's side-effects, and persists.
func (sc *StateContext) Transition(ctx context.Context, target types.OrderStatus) error {
	if !model.CanTransition(types.OrderStatus(sc.order.Status), target) {
		return apperror.NewBadRequestError(fmt.Sprintf(
			"cannot transition order from '%s' to '%s'",
			sc.order.Status, target,
		))
	}

	nextState, err := resolveState(target)
	if err != nil {
		return err
	}

	if err := nextState.Validate(sc.order); err != nil {
		return apperror.NewUnprocessableEntityError(err.Error())
	}

	from := types.OrderStatus(sc.order.Status)
	sc.order.Status = string(target)
	sc.current = nextState

	// Run transition side-effects
	if err := nextState.Next(ctx, sc); err != nil {
		// Roll back in-memory status if side-effect fails
		sc.order.Status = string(from)
		sc.current, _ = resolveState(from)
		return fmt.Errorf("state transition side-effect failed: %w", err)
	}

	// Persist transition via callback (injected by service)
	if sc.onTransition != nil {
		return sc.onTransition(ctx, sc.order, from, target)
	}
	return nil
}

// Current returns the active state.
func (sc *StateContext) Current() State { return sc.current }

// Order returns the underlying order (may have been mutated by states).
func (sc *StateContext) Order() *model.Order { return sc.order }

// resolveState maps a domain OrderStatus string to a concrete State.
func resolveState(status types.OrderStatus) (State, error) {
	switch status {
	case types.OrderStatusPending:
		return &PendingState{}, nil
	case types.OrderStatusConfirmed:
		return &ConfirmedState{}, nil
	case types.OrderStatusProcessing:
		return &ProcessingState{}, nil
	case types.OrderStatusShipped:
		return &ShippedState{}, nil
	case types.OrderStatusDelivered:
		return &DeliveredState{}, nil
	case types.OrderStatusCancelled:
		return &CancelledState{}, nil
	case types.OrderStatusRefunded:
		return &RefundedState{}, nil
	default:
		return nil, apperror.NewBadRequestError(fmt.Sprintf("unknown order status: %s", status))
	}
}

// Concrete States

// PendingState — order created, awaiting payment confirmation.
type PendingState struct{}

func (s *PendingState) GetStatus() types.OrderStatus { return types.OrderStatusPending }
func (s *PendingState) Validate(order *model.Order) error {
	if order.TotalAmount <= 0 {
		return fmt.Errorf("order total must be greater than zero")
	}
	if len(order.Items) == 0 {
		return fmt.Errorf("order must contain at least one item")
	}
	return nil
}
func (s *PendingState) Next(ctx context.Context, sc *StateContext) error {
	// No side-effects on initial creation
	return nil
}

// ConfirmedState — payment received, ready for fulfilment.
type ConfirmedState struct{}

func (s *ConfirmedState) GetStatus() types.OrderStatus { return types.OrderStatusConfirmed }
func (s *ConfirmedState) Validate(order *model.Order) error {
	return nil // Payment validation is done by PaymentService
}
func (s *ConfirmedState) Next(ctx context.Context, sc *StateContext) error {
	// Side-effect: reserve inventory (handled externally via onTransition callback)
	return nil
}

// ProcessingState — items are being picked and packed.
type ProcessingState struct{}

func (s *ProcessingState) GetStatus() types.OrderStatus { return types.OrderStatusProcessing }
func (s *ProcessingState) Validate(order *model.Order) error {
	return nil
}
func (s *ProcessingState) Next(ctx context.Context, sc *StateContext) error {
	return nil
}

// ShippedState — parcel dispatched; tracking number should be set.
type ShippedState struct{}

func (s *ShippedState) GetStatus() types.OrderStatus { return types.OrderStatusShipped }
func (s *ShippedState) Validate(order *model.Order) error {
	if order.TrackingNumber == "" {
		return fmt.Errorf("tracking number is required when marking an order as SHIPPED")
	}
	return nil
}
func (s *ShippedState) Next(ctx context.Context, sc *StateContext) error {
	// Side-effect: send shipping notification (handled externally)
	return nil
}

// DeliveredState — customer confirmed receipt.
type DeliveredState struct{}

func (s *DeliveredState) GetStatus() types.OrderStatus { return types.OrderStatusDelivered }
func (s *DeliveredState) Validate(order *model.Order) error {
	return nil
}
func (s *DeliveredState) Next(ctx context.Context, sc *StateContext) error {
	// Side-effect: deduct reserved stock permanently
	return nil
}

// CancelledState — terminal state; released reserved stock.
type CancelledState struct{}

func (s *CancelledState) GetStatus() types.OrderStatus { return types.OrderStatusCancelled }
func (s *CancelledState) Validate(order *model.Order) error {
	return nil
}
func (s *CancelledState) Next(ctx context.Context, sc *StateContext) error {
	// Side-effect: release reserved inventory (handled externally)
	return nil
}

// RefundedState — terminal state; refund initiated.
type RefundedState struct{}

func (s *RefundedState) GetStatus() types.OrderStatus { return types.OrderStatusRefunded }
func (s *RefundedState) Validate(order *model.Order) error {
	return nil
}
func (s *RefundedState) Next(ctx context.Context, sc *StateContext) error {
	// Side-effect: trigger payment refund (handled externally)
	return nil
}
