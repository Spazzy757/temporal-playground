package activities

import (
	"context"
	"fmt"
	"math/rand"

	"go.temporal.io/sdk/activity"
)

func SendEmail(ctx context.Context, name string) (string, error) {
	activity.GetLogger(ctx).Info("sending email", "to", name)
	return fmt.Sprintf("email sent to %s", name), nil
}

func ChargeCard(ctx context.Context, orderID string) error {
	activity.GetLogger(ctx).Info("charging card", "order", orderID)
	return nil
}

func RefundCard(ctx context.Context, orderID string) error {
	activity.GetLogger(ctx).Info("refunding card (compensation)", "order", orderID)
	return nil
}

func CreateOrder(ctx context.Context, orderID string) error {
	activity.GetLogger(ctx).Info("creating order", "order", orderID)
	return nil
}

// ShipOrder fails ~50% of the time so you can observe saga compensation in action.
func ShipOrder(ctx context.Context, orderID string) error {
	if rand.Intn(2) == 0 {
		return fmt.Errorf("shipping service unavailable for order %s", orderID)
	}
	activity.GetLogger(ctx).Info("order shipped", "order", orderID)
	return nil
}
