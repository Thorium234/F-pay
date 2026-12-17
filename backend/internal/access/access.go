// Package access defines company roles and the permissions granted to each role.
package access

// Company roles from the F-Pay specification.
const (
	RoleCompanyAdmin             = "COMPANY_ADMIN"
	RoleFinanceManager           = "FINANCE_MANAGER"
	RoleFinanceApprover          = "FINANCE_APPROVER"
	RoleFarmerRegistrationOffice = "FARMER_REGISTRATION_OFFICER"
	RoleDeliveryOfficer          = "DELIVERY_OFFICER"
	RoleAuditor                  = "AUDITOR"
)

// Permissions used by the SMS notification module.
const (
	PermNotificationsView   = "notifications.view"
	PermNotificationsManage = "notifications.manage"
)

// Permissions used by the farmer management module.
const (
	PermFarmersView   = "farmers.view"
	PermFarmersManage = "farmers.manage"
)

// Permissions used by farmer bank accounts.
const (
	PermBankAccountsView   = "bank_accounts.view"
	PermBankAccountsManage = "bank_accounts.manage"
)

// Permissions used by agricultural setup (locations, sectors and crops).
const (
	PermCompanyView   = "company.view"
	PermCompanyManage = "company.manage"
)

var rolePermissions = map[string][]string{
	RoleCompanyAdmin: {
		PermNotificationsView,
		PermNotificationsManage,
		PermFarmersView,
		PermFarmersManage,
		PermBankAccountsView,
		PermBankAccountsManage,
		PermCompanyView,
		PermCompanyManage,
	},
	RoleFinanceManager: {
		PermNotificationsView,
		PermNotificationsManage,
		PermFarmersView,
		PermBankAccountsView,
		PermBankAccountsManage,
		PermCompanyView,
	},
	RoleFinanceApprover: {
		PermNotificationsView,
		PermFarmersView,
		PermBankAccountsView,
		PermCompanyView,
	},
	RoleFarmerRegistrationOffice: {
		PermFarmersView,
		PermFarmersManage,
		PermBankAccountsView,
		PermBankAccountsManage,
		PermCompanyView,
	},
	RoleDeliveryOfficer: {
		PermFarmersView,
		PermCompanyView,
	},
	RoleAuditor: {
		PermNotificationsView,
		PermFarmersView,
		PermBankAccountsView,
		PermCompanyView,
	},
}

// IsValidRole reports whether role is a supported company role.
func IsValidRole(role string) bool {
	_, ok := rolePermissions[role]
	return ok
}

// PermissionsForRole returns a copy of the permissions granted to role.
func PermissionsForRole(role string) []string {
	perms := rolePermissions[role]
	out := make([]string, len(perms))
	copy(out, perms)
	return out
}

// HasPermission reports whether role grants permission.
func HasPermission(role, permission string) bool {
	for _, p := range rolePermissions[role] {
		if p == permission {
			return true
		}
	}
	return false
}
