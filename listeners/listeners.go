package listeners

import (
	laravel "go.laravel.com"

	"app/models"
)

var All = concat(
	audit[models.Category](),
	audit[models.Unit](),
	audit[models.Supplier](),
	audit[models.Warehouse](),
	audit[models.Product](),
)

func concat(groups ...[]laravel.Listener) []laravel.Listener {
	var all []laravel.Listener
	for _, group := range groups {
		all = append(all, group...)
	}

	return all
}
