package main

import (
	"addis-eats-api/internal/authentication"
	"addis-eats-api/internal/order"
	"addis-eats-api/internal/user"
)

func (app *application) canView(claims *auth.Claims, o order.Order) bool {
	if claims == nil {
		return false
	}

	switch user.Role(claims.Role) {
	case user.RoleCustomer:
		return o.UserID == claims.Subject
	case user.RoleCourier:
		return o.CourierID == "" || o.CourierID == claims.Subject
	case user.RoleRestaurant:
		return true
	default:
		return false
	}
}

func (app *application) canModify(claims *auth.Claims, o order.Order) bool {
	if claims == nil {
		return false
	}

	switch user.Role(claims.Role) {
	case user.RoleCourier:
		return o.CourierID == "" || o.CourierID == claims.Subject
	case user.RoleRestaurant:
		return true
	default:
		return false
	}
}

func (app *application) canCancel(claims *auth.Claims, o order.Order) bool {
	return claims != nil &&
		user.Role(claims.Role) == user.RoleCustomer &&
		o.UserID == claims.Subject &&
		o.Status == order.StatusPlaced.String()
}
