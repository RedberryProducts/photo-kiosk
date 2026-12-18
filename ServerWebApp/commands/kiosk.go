package commands

import (
	"context"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

type RegisterKiosk struct{}

func (*RegisterKiosk) Name() string { return "kiosk:register" }
func (*RegisterKiosk) Description() string {
	return "Register a kiosk and print the token for its .env"
}

func (*RegisterKiosk) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "NAME", Description: "The kiosk's name", Required: true, Many: true}}
}

func (*RegisterKiosk) Run(ctx context.Context, c *console.Console) error {
	token := models.NewKioskToken()
	kiosk := models.Kiosk{Name: strings.Join(c.Args, " "), TokenHash: models.HashKioskToken(token)}
	if err := model.Create(ctx, &kiosk); err != nil {
		return err
	}

	c.Successf("Registered kiosk %d. Put this in its .env; it is not shown again:", kiosk.ID)
	c.Line("KIOSK_TOKEN=" + token)

	return nil
}

type AssignKiosk struct{}

func (*AssignKiosk) Name() string { return "kiosk:assign" }
func (*AssignKiosk) Description() string {
	return "Attach a kiosk to an event, or detach it when no event is given"
}

func (*AssignKiosk) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "KIOSK", Description: "The kiosk's ID", Required: true},
		{Name: "EVENT", Description: "The event's ID; leave out to detach the kiosk"},
	}
}

func (*AssignKiosk) Run(ctx context.Context, c *console.Console) error {
	kiosk, err := model.Find[models.Kiosk](ctx, c.Args[0])
	if err != nil {
		return err
	}

	var eventID *int64
	if len(c.Args) > 1 {
		id, err := strconv.ParseInt(c.Args[1], 10, 64)
		if err != nil {
			return err
		}
		eventID = &id
	}

	if err := actions.AssignKiosk(ctx, &kiosk, eventID); err != nil {
		return err
	}

	if eventID == nil {
		c.Successf("Kiosk %d is detached and blocked.", kiosk.ID)
	} else {
		c.Successf("Kiosk %d is attached to event %d.", kiosk.ID, *eventID)
	}

	return nil
}
