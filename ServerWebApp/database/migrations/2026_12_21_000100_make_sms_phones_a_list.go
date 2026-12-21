package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func makeSMSPhonesAList(ctx context.Context) error {
	if err := schema.Alter(ctx, "kiosks", func(table *schema.Blueprint) {
		table.JSON("sms_phones").Default("[]")
	}); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "update kiosks set sms_phones = json_build_array(sms_phone) where sms_phone is not null"); err != nil {
		return err
	}

	return schema.Alter(ctx, "kiosks", func(table *schema.Blueprint) {
		table.DropColumn("sms_phone")
	})
}
