package seeders

import (
	"context"
	"errors"

	laravel "go.laravel.com"
	"go.laravel.com/hash"

	"zemperlead/database/factories"
	"zemperlead/models"
	"zemperlead/services"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	// _, err := factories.User.CreateMany(ctx, 10)

	admin := services.From(ctx)
	if len(admin.SuperadminPassword) < 8 {
		return errors.New("SUPERADMIN_PASSWORD es obligatorio en .env y debe tener al menos 8 caracteres")
	}

	password, err := hash.Make(ctx, admin.SuperadminPassword)
	if err != nil {
		return err
	}

	_, err = factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Administrador"
		user.Email = admin.SuperadminEmail
		user.Password = password
	})

	return err
}
