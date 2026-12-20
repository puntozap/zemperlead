package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&MakeScreen{},
	&MakeController{},
	&TenantCreate{},
	&TenantMigrate{},
	&MakePage{},
}
