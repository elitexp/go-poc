package graph

import (
	ormcontract "github.com/goravel/framework/contracts/database/orm"

	"goravel/app/facades"
)

func officeUserRolesQuery(roles []string, includeDeactivated *bool) ormcontract.Query {
	query := facades.Orm().Query().
		Table("office_user_roles").
		Select("office_user_roles.*").
		Join("JOIN users ON users.id = office_user_roles.user_id").
		Join("JOIN office_roles ON office_roles.id = office_user_roles.role_id").
		WhereNotNull("users.email_verified_at")

	if includeDeactivated == nil || !*includeDeactivated {
		query = query.WhereNull("office_user_roles.deactivated_at")
	}

	if len(roles) > 0 {
		query = query.WhereIn("office_roles.name", stringSliceToAny(roles))
	}

	return query
}

func stringSliceToAny(values []string) []any {
	items := make([]any, len(values))
	for i, value := range values {
		items[i] = value
	}
	return items
}
